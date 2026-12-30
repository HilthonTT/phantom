use super::{CurTransactionStatus, EDU_LIMIT, TransactionStatus};
use crate::net::sending::{Destination, SendingEvent, Service, data::QueueItem};
use phantom_core::{
    Result, result::LogErr, stream::ReadyExt,
    time::exponential_backoff::continue_exponential_backoff_secs, tracing,
};

impl Service {
    #[tracing::instrument(
        name = "select",
        level = "debug",
        skip_all,
        fields(
            ?dest,
            new_events = %new_events.len(),
        ),
    )]
    pub(super) async fn select_events(
        &self,
        dest: &Destination,
        new_events: Vec<QueueItem>,
        statuses: &mut CurTransactionStatus,
        revive: bool,
    ) -> Result<Option<Vec<SendingEvent>>> {
        let (allow, retry) = self.select_events_current(dest, statuses, revive)?;

        if !allow {
            return Ok(None);
        }

        let _cork = self.db.db.engine.cork_guard();
        let mut events = Vec::new();

        if retry {
            self.db
                .active_requests_for(dest)
                .ready_for_each(|(_, e)| events.push(e))
                .await;

            self.push_edus(dest, &mut events).await?;

            return Ok(Some(events));
        }

        if !new_events.is_empty() {
            self.db.mark_as_active(new_events.iter())?;
            for (_, e) in new_events {
                events.push(e);
            }
        }

        self.push_edus(dest, &mut events).await?;

        Ok(Some(events))
    }

    /// Adds the EDUs a server has not had yet. They are not stored as active,
    /// so how far they reach is kept aside until the server has taken them:
    /// after a failure the retry selects them again.
    async fn push_edus(&self, dest: &Destination, events: &mut Vec<SendingEvent>) -> Result {
        let Destination::Federation(server_name) = dest else {
            return Ok(());
        };

        let Ok((edus, last_count)) = self.select_edus(server_name).await else {
            return Ok(());
        };

        debug_assert!(edus.len() <= EDU_LIMIT, "exceeded edus limit");
        if edus.is_empty() {
            return self.db.set_latest_educount(server_name, last_count);
        }

        events.extend(edus.into_iter().map(SendingEvent::Edu));
        self.unconfirmed_educounts
            .lock()
            .expect("locked")
            .insert(server_name.clone(), last_count);

        Ok(())
    }

    /// Records that a server has taken the EDUs last sent to it.
    pub(super) fn confirm_edus(&self, dest: &Destination) {
        let Destination::Federation(server_name) = dest else {
            return;
        };

        let count = self
            .unconfirmed_educounts
            .lock()
            .expect("locked")
            .remove(server_name);

        if let Some(count) = count {
            self.db
                .set_latest_educount(server_name, count)
                .log_err()
                .ok();
        }
    }

    fn select_events_current(
        &self,
        dest: &Destination,
        statuses: &mut CurTransactionStatus,
        revive: bool,
    ) -> Result<(bool, bool)> {
        let (mut allow, mut retry) = (true, false);
        statuses
            .entry(dest.clone())
            .and_modify(|e| match e {
                TransactionStatus::Failed(tries, time) => {
                    let min = self.server.config.network.sender_timeout;
                    let max = self.server.config.network.sender_retry_backoff_limit;
                    if !revive
                        && continue_exponential_backoff_secs(min, max, time.elapsed(), *tries)
                        && !matches!(dest, Destination::Appservice(_))
                    {
                        allow = false;
                    } else {
                        retry = true;
                        *e = TransactionStatus::Retrying(*tries);
                    }
                }
                TransactionStatus::Running | TransactionStatus::Retrying(_) => {
                    allow = false;
                }
            })
            .or_insert(TransactionStatus::Running);

        Ok((allow, retry))
    }
}
