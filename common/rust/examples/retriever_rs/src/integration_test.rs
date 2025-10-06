#[cfg(test)]
mod test {
    use std::sync::Arc;

    use anyhow::Context;
    use axum::{
        body::Body,
        http::{self, Request, StatusCode},
    };
    use chrono::Duration;
    use scylla::{frame::value::Timestamp, Session as ScyllaSession};
    use serde_json::{json, Value};
    use tower::ServiceExt; // for `app.oneshot()

    use crate::svc::Service;

    #[tokio::test]
    async fn everything_works() {
        env_logger::init();

        let docker_cli = docker::new_client();
        let (svc, scylla_session, _scylla_app) = init_all(&docker_cli).await;

        scylla_session
            .query(
                "INSERT INTO sessions (subject_id, start, end) VALUES (?, ?, ?)",
                (
                    "somebody147",
                    Timestamp(Duration::milliseconds(100)),
                    Timestamp(Duration::milliseconds(200)),
                ),
            )
            .await
            .context("failed to insert data")
            .unwrap();

        let app = crate::handlers::app(svc);

        let req = Request::builder()
            .method(http::Method::GET)
            .uri("/sessions/somebody147")
            .header(http::header::CONTENT_TYPE, mime::APPLICATION_JSON.as_ref())
            .body(Body::empty())
            .unwrap();

        let response = app.oneshot(req).await.unwrap();

        assert_eq!(response.status(), StatusCode::OK);

        let body = hyper::body::to_bytes(response.into_body()).await.unwrap();
        let body: Value = serde_json::from_slice(&body)
            .context("invalid json in response")
            .unwrap();

        let exp_json = json!({
            "sessions": [
                {
                    "start_ms": 100,
                    "end_ms": 200,
                }
            ]
        });

        assert_eq!(body, exp_json);
    }

    async fn init_all(
        docker_cli: &'_ docker::Client,
    ) -> (
        Service,
        Arc<ScyllaSession>,
        scylladb::ApplicationScylladb<'_>,
    ) {
        use scylladb::ApplicationScylladb;

        let scylla_app = ApplicationScylladb::new(docker_cli);

        scylla_app.create_keyspace("test_ks").await;

        let session = scylla_app
            .session_builder()
            .use_keyspace("test_ks", true)
            .build()
            .await
            .context("failed to init session")
            .unwrap();

        let create_table_q = r#"
            CREATE TABLE sessions (
                subject_id TEXT,
                start TIMESTAMP,
                end TIMESTAMP,

                PRIMARY KEY((subject_id), start, end)
            )
        "#;

        session
            .query(create_table_q, ())
            .await
            .context("failed to create sessions table")
            .unwrap();

        let session = Arc::new(session);

        (Service::new(session.clone()), session, scylla_app)
    }
}
