use axum::{
    body,
    extract::{Extension, Path},
    http::StatusCode,
    response::{IntoResponse, Response},
    routing::get,
    Json, Router,
};
use serde::Serialize;
use tower::ServiceBuilder;
use tower_http::{add_extension::AddExtensionLayer, trace::TraceLayer};

use crate::svc::{Service, SubjectSession};

pub fn app(svc: Service) -> Router {
    Router::new()
        .route("/sessions/:subject_id", get(list_sessions))
        // Add middleware to all routes
        .layer(
            ServiceBuilder::new()
                .layer(TraceLayer::new_for_http())
                .layer(AddExtensionLayer::new(svc))
                .into_inner(),
        )
}

async fn list_sessions(
    Path(subject_id): Path<String>,
    Extension(svc): Extension<Service>,
) -> impl IntoResponse {
    #[derive(Serialize)]
    struct RespEnvelope {
        sessions: Vec<SubjectSession>,
    }

    let sessions = svc.list_sessions(&subject_id).await.map_err(|err| {
        // NB: this can be done better (an error handing mw)
        log::error!("service error: {:?}", err);

        SimpleError("service error".to_string())
    })?;

    Ok(Json(RespEnvelope { sessions })) as Result<_, SimpleError>
}

#[derive(Debug)]
struct SimpleError(pub String);

impl IntoResponse for SimpleError {
    fn into_response(self) -> Response {
        Response::builder()
            .status(StatusCode::INTERNAL_SERVER_ERROR)
            .body(body::boxed(body::Full::from(self.0)))
            .unwrap()
    }
}
