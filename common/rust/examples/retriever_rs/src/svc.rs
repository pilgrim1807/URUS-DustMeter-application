use std::sync::Arc;

use anyhow::{Context, Result};
use chrono::Duration;
use scylla::{IntoTypedRows, Session as ScyllaSession};
use serde::Serialize;

#[derive(Debug, Serialize)]
pub struct SubjectSession {
    #[serde(rename(serialize = "start_ms"))]
    start: i64,
    #[serde(rename(serialize = "end_ms"))]
    end: i64,
}

#[derive(Clone)]
pub struct Service {
    scylla_session: Arc<ScyllaSession>,
}

impl Service {
    pub fn new(scylla_session: Arc<ScyllaSession>) -> Service {
        Service { scylla_session }
    }

    pub async fn list_sessions(&self, subject_id: &str) -> Result<Vec<SubjectSession>> {
        // NB: unpaged query
        let mb_rows = self
            .scylla_session
            .query(
                "SELECT start, end FROM sessions WHERE subject_id = ?",
                (subject_id,),
            )
            .await
            .context("select query failed")?
            .rows;

        let mut res = vec![];

        if let Some(rows) = mb_rows {
            for row in rows.into_typed::<(Duration, Duration)>() {
                let (start, end) = dbg!(row.context("failed to get typed row values"))?;

                res.push(SubjectSession {
                    start: start.num_milliseconds(),
                    end: end.num_milliseconds(),
                });
            }
        }

        Ok(res)
    }
}
