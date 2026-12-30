use std::time::SystemTime;

use axum::{
    extract::State,
    response::{IntoResponse, Redirect},
};
use phantom_core::{Err, Result, bool::BoolExt, err, rand};
use phantom_service::{
    Services,
    auth::oauth::server::{AUTH_REQUEST_LIFETIME, AuthRequest},
};
use serde::Deserialize;
use url::Url;

use super::{OIDC_REQ_ID_LENGTH, authorization_sso_url, query_error, registration::is_loopback};
use crate::router::ClientIp;

#[derive(Debug, Deserialize)]
pub(crate) struct AuthorizeParams {
    client_id: String,
    redirect_uri: String,
    response_type: String,
    response_mode: Option<String>,
    scope: String,
    state: Option<String>,
    nonce: Option<String>,
    code_challenge: Option<String>,
    code_challenge_method: Option<String>,
    #[serde(default)]
    idp_id: Option<String>,
    #[serde(default)]
    prompt: Option<String>,
}

pub(crate) async fn authorize_route(
    State(services): State<crate::router::State>,
    ClientIp(client): ClientIp,
    request: axum::extract::Request,
) -> Result<impl IntoResponse> {
    let oidc = services.oauth.get_server()?;
    services.oauth.check_rate_limit(client)?;

    let query = request.uri().query().unwrap_or_default();
    let params: AuthorizeParams = serde_html_form::from_str(query).map_err(|e| query_error(&e))?;

    if params.response_type != "code" {
        return Err!(Request(InvalidParam(
            "Only response_type=code is supported"
        )));
    }

    let response_mode = params.response_mode.as_deref().unwrap_or("query");
    if !matches!(response_mode, "query" | "fragment") {
        return Err!(Request(InvalidParam(
            "Only response_mode=query or response_mode=fragment is supported"
        )));
    }

    // RFC 7636 / MSC2964: require an explicit S256 challenge; bare `plain` is
    // rejected.
    match (
        &params.code_challenge,
        params.code_challenge_method.as_deref(),
    ) {
        (None, _) if services.config.oidc.oidc_require_pkce => {
            return Err!(Request(InvalidParam(
                "code_challenge is required (PKCE with S256)"
            )));
        }

        (Some(_), method) if method != Some("S256") => {
            return Err!(Request(InvalidParam(
                "Only code_challenge_method=S256 is supported"
            )));
        }

        _ => {}
    }

    validate_redirect_uri(&services, &params).await?;

    let now = SystemTime::now();
    let req_id = rand::string(OIDC_REQ_ID_LENGTH);
    let base = oidc.issuer_url()?;
    let base = base.trim_end_matches('/');

    let idp_id: Option<String> = match params.idp_id.as_deref() {
        // The native page offers local accounts alongside every provider.
        None if services.config.oidc.oidc_native_auth => None,

        Some(requested) => services
            .oauth
            .providers
            .find_config(requested)
            .map(|provider| Some(provider.id().to_owned()))
            .map_err(|_| err!(Request(InvalidParam("Unrecognized identity provider"))))?,

        None => services
            .oauth
            .providers
            .get_default_id()
            .ok_or_else(|| {
                err!(Config(
                    "identity_provider",
                    "No identity provider configured"
                ))
            })
            .map(Some)?,
    };

    let auth_req = AuthRequest {
        client_id: params.client_id,
        redirect_uri: params.redirect_uri,
        scope: params.scope,
        state: params.state,
        nonce: params.nonce,
        code_challenge: params.code_challenge,
        code_challenge_method: params.code_challenge_method,
        // The IdP that authenticated the user, tagged on the device at token
        // exchange; absent in native mode (the account is local).
        idp_id,
        local_auth_selected: false,
        response_mode: params.response_mode,
        created_at: now,
        expires_at: now.checked_add(AUTH_REQUEST_LIFETIME).unwrap_or(now),
    };

    oidc.store_auth_request(&req_id, &auth_req)?;

    let Some(idp_id) = auth_req.idp_id.as_deref() else {
        let view = match params.prompt.as_deref() {
            Some("create") => "register",
            _ => "login",
        };

        let native_url = Url::parse(&format!("{base}/_phantom/oidc/native"))
            .map_err(|_| err!(error!("Failed to build native auth URL")))
            .map(|mut url| {
                url.query_pairs_mut()
                    .append_pair("oidc_req_id", &req_id)
                    .append_pair("view", view);

                url
            })?;

        return Ok(Redirect::temporary(native_url.as_str()));
    };

    let sso_url = authorization_sso_url(base, idp_id, &req_id)?;

    Ok(Redirect::temporary(sso_url.as_str()))
}

async fn validate_redirect_uri(services: &Services, params: &AuthorizeParams) -> Result {
    services
        .oauth
        .get_server()
        .expect("OIDC already configured")
        .get_client(&params.client_id)
        .await?
        .redirect_uris
        .iter()
        .any(|uri| redirect_uri_matches(uri, &params.redirect_uri))
        .into_option()
        .ok_or_else(|| {
            err!(Request(InvalidParam(
                "redirect_uri not registered for this client"
            )))
        })
}

fn redirect_uri_matches(registered: &str, requested: &str) -> bool {
    match (Url::parse(registered), Url::parse(requested)) {
        (..) if registered == requested => true,
        (Ok(reg), Ok(req)) if is_loopback_redirect(&reg) && is_loopback_redirect(&req) => {
            reg.scheme() == req.scheme()
                && reg.host_str() == req.host_str()
                && reg.path() == req.path()
                && reg.query() == req.query()
                && reg.fragment() == req.fragment()
        }

        _ => false,
    }
}

fn is_loopback_redirect(uri: &Url) -> bool {
    uri.scheme() == "http" && is_loopback(uri)
}

#[cfg(test)]
mod tests {
    use super::redirect_uri_matches;

    #[test]
    fn a_loopback_redirect_takes_any_port() {
        for host in ["127.0.0.1", "[::1]", "localhost"] {
            assert!(
                redirect_uri_matches(
                    &format!("http://{host}/cb"),
                    &format!("http://{host}:49152/cb")
                ),
                "{host}"
            );
        }

        assert!(!redirect_uri_matches(
            "http://localhost/cb",
            "http://localhost:49152/other"
        ));
        assert!(!redirect_uri_matches(
            "http://app.test/cb",
            "http://app.test:49152/cb"
        ));
        assert!(!redirect_uri_matches(
            "http://localhost/cb",
            "http://127.0.0.1:49152/cb"
        ));
    }
}
