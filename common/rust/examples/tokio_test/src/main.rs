#![warn(rust_2018_idioms)]

use env_logger;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    env_logger::init();

    common_lib::log_greetings();

    Ok(())
}
