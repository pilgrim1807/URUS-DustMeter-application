use std::{net::SocketAddr, sync::Arc};

use anyhow::{Context, Result};
use scylla::SessionBuilder;

mod config;
mod handlers;
#[cfg(test)]
mod integration_test;
mod svc;

use svc::Service;

pub struct AppState {
    pub svc: Service,
}

#[tokio::main]
async fn main() -> Result<()> {
    env_logger::init();

    use crate::config;

    let cfg = config::MyConfig::new()?;

    dbg!(&cfg);

    let scylla_session = SessionBuilder::new()
        .known_node(cfg.scylla_host)
        .use_keyspace("sessions_ks", true)
        .build()
        .await
        .context("failed to init scylla session")?;

    let app = handlers::app(Service::new(Arc::new(scylla_session)));

    axum::Server::bind(&SocketAddr::from(([127, 0, 0, 1], 3000)))
        .serve(app.into_make_service())
        .await
        .unwrap();

    Ok(())
}
