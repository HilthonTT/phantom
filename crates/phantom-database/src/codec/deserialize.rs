use arrayvec::ArrayVec;
use std::any::type_name;

use phantom_core::{Error, Result, checked, err, result::DebugInspect, text};
use serde::{
    Deserialize, de,
    de::{DeserializeSeed, Visitor},
};

use super::unhandled;

#[cfg_attr(
	unabridged,
	tracing::instrument(
		name = "deserialize",
		level = "trace",
		skip_all,
		fields(len = %buf.len()),
	)
)]
pub fn from_slice<'a, T>(buf: &'a [u8]) -> Result<T>
where
    T: Deserialize<'a>,
{
    let mut deserializer = Deserializer {
        buf,
        pos: 0,
        rec: 0,
        seq: false,
    };

    T::deserialize(&mut deserializer).debug_inspect(|_| {
        deserializer
            .finished()
            .expect("deserialization failed to consume trailing bytes");
    })
}

pub(crate) struct Deserializer<'de> {
    buf: &'de [u8],
    pos: usize,
    rec: usize,
    seq: bool,
}

#[derive(Debug, Deserialize)]
pub struct Ignore;

#[derive(Debug, Deserialize)]
pub struct IgnoreAll;

impl<'de> Deserializer<'de> {
    const SEP: u8 = super::serialize::SEP;

    fn finished(&self) -> Result<()> {
        let pos = self.pos;
        let len = self.buf.len();
        let parsed = &self.buf[0..pos];
        let unparsed = &self.buf[pos..];
        let remain = self.remaining()?;
        let trailing_sep = remain == 1 && unparsed[0] == Self::SEP;
        (remain == 0 || trailing_sep)
            .then_some(())
            .ok_or(err!(SerdeDe(
                "{remain} trailing of {len} bytes not deserialized.\n{parsed:?}\n{unparsed:?}",
            )))
    }

    #[inline]
    fn sequence_start(&mut self) {
        debug_assert!(!self.seq, "Nested sequences are not handled at this time");
        self.seq = true;
    }

    #[inline]
    fn record_ignore(&mut self) {
        if self.seq {
            self.record_next();
        } else {
            self.record_ignore_all();
        }
    }

    #[inline]
    fn record_ignore_all(&mut self) {
        self.record_trail();
    }

    #[inline]
    fn record_next(&mut self) -> &'de [u8] {
        self.buf[self.pos..]
            .split(|b| *b == Deserializer::SEP)
            .inspect(|record| self.inc_pos(record.len()))
            .next()
            .expect("remainder of buf even if SEP was not found")
    }

    #[inline]
    fn record_peek_byte(&self) -> Option<u8> {
        let started = self.pos != 0 || self.rec > 0;
        let buf = &self.buf[self.pos..];
        debug_assert!(
            !started || buf[0] == Self::SEP,
            "Missing expected record separator at current position"
        );

        buf.get::<usize>(started.into()).copied()
    }

    #[inline]
    fn record_start(&mut self) {
        let started = self.pos != 0 || self.rec > 0;
        debug_assert!(
            !started || self.buf[self.pos] == Self::SEP,
            "Missing expected record separator at current position"
        );

        self.inc_pos(started.into());
        self.inc_rec(1);
    }

    #[inline]
    fn record_trail(&mut self) -> &'de [u8] {
        let record = &self.buf[self.pos..];
        self.inc_pos(record.len());
        record
    }

    #[inline]
    #[cfg_attr(
		unabridged,
		tracing::instrument(
			level = "trace",
			skip(self),
			fields(
				len = self.buf.len(),
				rem = self.remaining().unwrap_or_default().saturating_sub(n),
			),
		)
	)]
    fn inc_pos(&mut self, n: usize) {
        self.pos = self.pos.saturating_add(n);
        debug_assert!(self.pos <= self.buf.len(), "pos out of range");
    }

    #[inline]
    fn inc_rec(&mut self, n: usize) {
        self.rec = self.rec.saturating_add(n);
    }

    #[inline]
    fn remaining(&self) -> Result<usize> {
        let pos = self.pos;
        let len = self.buf.len();
        checked!(len - pos)
    }
}

impl<'a, 'de: 'a> de::Deserializer<'de> for &'a mut Deserializer<'de> {
    type Error = Error;

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_seq<V>(self, visitor: V) -> Result<V::Value>
    where
        V: Visitor<'de>,
    {
        self.sequence_start();
        visitor.visit_seq(self)
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip(self, visitor)))]
    fn deserialize_tuple<V>(self, _len: usize, visitor: V) -> Result<V::Value>
    where
        V: Visitor<'de>,
    {
        self.sequence_start();
        visitor.visit_seq(self)
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip(self, visitor)))]
    fn deserialize_tuple_struct<V>(
        self,
        _name: &'static str,
        _len: usize,
        visitor: V,
    ) -> Result<V::Value>
    where
        V: Visitor<'de>,
    {
        self.sequence_start();
        visitor.visit_seq(self)
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_map<V>(self, visitor: V) -> Result<V::Value>
    where
        V: Visitor<'de>,
    {
        let input = self.record_next();
        let mut d = serde_json::Deserializer::from_slice(input);
        d.deserialize_map(visitor).map_err(Into::into)
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip(self, visitor)))]
    fn deserialize_struct<V>(
        self,
        name: &'static str,
        fields: &'static [&'static str],
        visitor: V,
    ) -> Result<V::Value>
    where
        V: Visitor<'de>,
    {
        let input = self.record_next();
        let mut d = serde_json::Deserializer::from_slice(input);
        d.deserialize_struct(name, fields, visitor)
            .map_err(Into::into)
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip(self, visitor)))]
    fn deserialize_unit_struct<V>(self, name: &'static str, visitor: V) -> Result<V::Value>
    where
        V: Visitor<'de>,
    {
        match name {
            "Ignore" => self.record_ignore(),
            "IgnoreAll" => self.record_ignore_all(),
            _ => unhandled!("Unrecognized deserialization Directive {name:?}"),
        }

        visitor.visit_unit()
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip(self, visitor)))]
    fn deserialize_newtype_struct<V>(self, name: &'static str, visitor: V) -> Result<V::Value>
    where
        V: Visitor<'de>,
    {
        match name {
            "$serde_json::private::RawValue" => visitor.visit_map(self),
            "Cbor" => visitor
                .visit_newtype_struct(&mut minicbor_serde::Deserializer::new(self.record_trail()))
                .map_err(|e| Self::Error::SerdeDe(e.to_string().into())),

            _ => visitor.visit_newtype_struct(self),
        }
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip(self, _visitor)))]
    fn deserialize_enum<V>(
        self,
        _name: &'static str,
        _variants: &'static [&'static str],
        _visitor: V,
    ) -> Result<V::Value>
    where
        V: Visitor<'de>,
    {
        unhandled!("deserialize Enum not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_option<V: Visitor<'de>>(self, visitor: V) -> Result<V::Value> {
        if self
            .buf
            .get(self.pos)
            .is_none_or(|b| *b == Deserializer::SEP)
        {
            visitor.visit_none()
        } else {
            visitor.visit_some(self)
        }
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_bool<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize bool not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_i8<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize i8 not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_i16<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize i16 not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_i32<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize i32 not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_i64<V: Visitor<'de>>(self, visitor: V) -> Result<V::Value> {
        const BYTES: usize = size_of::<i64>();

        let end = self.pos.saturating_add(BYTES).min(self.buf.len());
        let bytes: ArrayVec<u8, BYTES> = self.buf[self.pos..end].try_into()?;
        let bytes = bytes
            .into_inner()
            .map_err(|_| Self::Error::SerdeDe("i64 buffer underflow".into()))?;

        self.inc_pos(BYTES);
        visitor.visit_i64(i64::from_be_bytes(bytes))
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_u8<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!(
            "deserialize u8 not implemented; try dereferencing the Handle for [u8] access \
			 instead"
        )
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_u16<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize u16 not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_u32<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize u32 not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_u64<V: Visitor<'de>>(self, visitor: V) -> Result<V::Value> {
        const BYTES: usize = size_of::<u64>();

        let end = self.pos.saturating_add(BYTES).min(self.buf.len());
        let bytes: ArrayVec<u8, BYTES> = self.buf[self.pos..end].try_into()?;
        let bytes = bytes
            .into_inner()
            .map_err(|_| Self::Error::SerdeDe("u64 buffer underflow".into()))?;

        self.inc_pos(BYTES);
        visitor.visit_u64(u64::from_be_bytes(bytes))
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_f32<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize f32 not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_f64<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize f64 not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_char<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize char not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_str<V: Visitor<'de>>(self, visitor: V) -> Result<V::Value> {
        let input = self.record_next();
        let out = deserialize_str(input)?;
        visitor.visit_borrowed_str(out)
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_string<V: Visitor<'de>>(self, visitor: V) -> Result<V::Value> {
        let input = self.record_next();
        let out = text::string_from_bytes(input)?;
        visitor.visit_string(out)
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_bytes<V: Visitor<'de>>(self, visitor: V) -> Result<V::Value> {
        let input = self.record_trail();
        visitor.visit_borrowed_bytes(input)
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_byte_buf<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize Byte Buf not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_unit<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize Unit not implemented")
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_identifier<V: Visitor<'de>>(self, visitor: V) -> Result<V::Value> {
        let input = "$serde_json::private::RawValue";
        visitor.visit_borrowed_str(input)
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip_all))]
    fn deserialize_ignored_any<V: Visitor<'de>>(self, _visitor: V) -> Result<V::Value> {
        unhandled!("deserialize Ignored Any not implemented")
    }

    #[cfg_attr(
		unabridged,
		tracing::instrument(level = "trace", skip_all, fields(?self.buf))
	)]
    fn deserialize_any<V: Visitor<'de>>(self, visitor: V) -> Result<V::Value> {
        // Which serde crate the impl names itself after has changed between
        // releases, so only the type and its visitor are looked for.
        debug_assert!(
            type_name::<V>().contains("serde_json::value::Value")
                && type_name::<V>().ends_with("ValueVisitor"),
            "deserialize_any: type not expected: {}",
            type_name::<V>()
        );

        match self.record_peek_byte() {
            Some(b'{') => self.deserialize_map(visitor),
            Some(b'[') => serde_json::Deserializer::from_slice(self.record_next())
                .deserialize_seq(visitor)
                .map_err(Into::into),

            // A scalar written through `Json` is quoted JSON, and one written
            // raw, as a time zone is, is the bare text.
            _ => {
                let record = self.record_next();
                match serde_json::from_slice::<serde_json::Value>(record) {
                    Ok(value) => value.deserialize_any(visitor).map_err(Into::into),
                    Err(_) => visitor.visit_borrowed_str(str::from_utf8(record)?),
                }
            }
        }
    }
}

impl<'a, 'de: 'a> de::SeqAccess<'de> for &'a mut Deserializer<'de> {
    type Error = Error;

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip(self, seed)))]
    fn next_element_seed<T>(&mut self, seed: T) -> Result<Option<T::Value>>
    where
        T: DeserializeSeed<'de>,
    {
        if self.pos >= self.buf.len() {
            return Ok(None);
        }

        self.record_start();
        seed.deserialize(&mut **self).map(Some)
    }
}

impl<'a, 'de: 'a> de::MapAccess<'de> for &'a mut Deserializer<'de> {
    type Error = Error;

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip(self, seed)))]
    fn next_key_seed<K>(&mut self, seed: K) -> Result<Option<K::Value>>
    where
        K: DeserializeSeed<'de>,
    {
        seed.deserialize(&mut **self).map(Some)
    }

    #[cfg_attr(unabridged, tracing::instrument(level = "trace", skip(self, seed)))]
    fn next_value_seed<V>(&mut self, seed: V) -> Result<V::Value>
    where
        V: DeserializeSeed<'de>,
    {
        seed.deserialize(&mut **self)
    }
}

#[inline]
fn deserialize_str(input: &[u8]) -> Result<&str> {
    text::str_from_bytes(input)
}

#[cfg(disable)]
#[inline]
fn deserialize_str(input: &[u8]) -> Result<&str> {
    unsafe { std::str::from_utf8_unchecked(input) }
}
