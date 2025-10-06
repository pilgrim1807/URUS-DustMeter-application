use futures::join;
use log::info;

use rdkafka::config::ClientConfig;
use rdkafka::consumer::{CommitMode, Consumer, StreamConsumer};
use rdkafka::message::OwnedHeaders;
use rdkafka::producer::{FutureProducer, FutureRecord};
use rdkafka::util::{get_rdkafka_version, Timeout};
use rdkafka::Message;

mod utils;

async fn do_stuff(brokers: &str, topic_name: &str) {
    let producer: FutureProducer = ClientConfig::new()
        .set("bootstrap.servers", brokers)
        .set("message.timeout.ms", "50000")
        .set("debug", "all")
        .create()
        .expect("Producer creation failed");

    let consumer: StreamConsumer = ClientConfig::new()
        .set("bootstrap.servers", brokers)
        .set("session.timeout.ms", "6000")
        .set("debug", "all")
        .set("auto.offset.reset", "smallest")
        // NB: if you want to consume paritions manually, set 'group.id' to a random string
        // and set 'enable.auto.commit' to 'false', so 'group.id' won't ever be used
        // (and probably don't use conusmer.subscribe(), use consumer.assign() instead)
        .set("group.id", "rust-rdkafka-roundtrip-example-123")
        .set("enable.auto.commit", "false")
        .create()
        .expect("Consumer creation failed");

    join!(
        // run it concurrently
        produce(producer, topic_name, 10),
        consume(consumer, topic_name, 10),
    );
}

async fn produce(producer: FutureProducer, topic: &str, n: u64) {
    for i in 1..=n {
        let delivery_status = producer
            .send(
                FutureRecord::to(topic)
                    .payload(&format!("Message {}", i))
                    .key(&format!("Key {}", i))
                    .headers(OwnedHeaders::new().add("header_key", "header_value")),
                Timeout::Never,
            )
            .await
            .unwrap();

        info!("PRODUCER: sent message #{} ({:?})", i, delivery_status);
    }
}

async fn consume(consumer: StreamConsumer, topic: &str, n: u64) {
    consumer.subscribe(&[topic]).unwrap();

    let mut n_recvd = 0;
    loop {
        let msg = consumer.recv().await.unwrap();

        let payload = match msg.payload_view::<str>() {
            None => "",
            Some(r) => r.unwrap(),
        };

        info!("CONSUMER: got message: {:?}", payload);

        consumer.commit_message(&msg, CommitMode::Async).unwrap();

        n_recvd += 1;
        if n_recvd >= n {
            break;
        }
    }
}

#[tokio::main]
async fn main() {
    let (version_n, version_s) = get_rdkafka_version();
    info!("rd_kafka_version: 0x{:08x}, {}", version_n, version_s);

    let topic = "topic123";
    let brokers = "127.0.0.1:9092";

    // NB: dont't forget to set up logging, so rdkafka's debug logs are visible
    utils::setup_logger(true, Some("rdkafka=info"));

    // you can set it to 'trace' if you want some to debug the stuff:
    // utils::setup_logger(true, Some("rdkafka=trace"));

    do_stuff(brokers, topic).await;
}
