package mypackage;

import java.sql.Time;
import java.util.Arrays;
import java.util.Properties;
import java.util.concurrent.CountDownLatch;

import org.apache.kafka.common.serialization.Serdes;
import org.apache.kafka.streams.KafkaStreams;
import org.apache.kafka.streams.StreamsBuilder;
import org.apache.kafka.streams.StreamsConfig;
import org.apache.kafka.streams.Topology;
import org.apache.kafka.streams.kstream.KStream;

/**
 * LineSplit
 */
public class LineSplit {

    public static void main(String[] args) {
        System.out.println("fucking shit");

        Properties props = new Properties();
        props.put(StreamsConfig.APPLICATION_ID_CONFIG, "streams-pipe");
        props.put(StreamsConfig.BOOTSTRAP_SERVERS_CONFIG, "localhost:9092");
        props.put(StreamsConfig.DEFAULT_KEY_SERDE_CLASS_CONFIG, Serdes.String().getClass());
        props.put(StreamsConfig.DEFAULT_VALUE_SERDE_CLASS_CONFIG, Serdes.String().getClass());
        // StreamsConfig.beg
        props.put(StreamsConfig.COMMIT_INTERVAL_MS_CONFIG, 1000);

        Topology topo = getTopology();
        System.out.println(topo.describe());

        final var streams = new KafkaStreams(topo, props);

        final var latch = new CountDownLatch(1);
        Runtime.getRuntime().addShutdownHook(new Thread() {
            @Override
            public void run() {
                streams.close();
                latch.countDown();
            }
        });

        try {
            streams.start();
            latch.await();
        } catch (Exception e) {
            // TODO: handle exception
            System.out.println("pizdec");
            System.out.println(e);
            System.exit(1);
        }
    }

    public static int getAnswer() {
        return 42;
    }

    public static Topology getTopology() {
        final var builder = new StreamsBuilder();
        var source = builder.<String, String>stream("streams-plaintext-input");

        var words = source.flatMapValues(v -> Arrays.asList(v.split("\\W+")));

        words.to("streams-line-split-out");
        words.foreach((k, w) -> System.out.println(w));

        return builder.build();
    }
}
