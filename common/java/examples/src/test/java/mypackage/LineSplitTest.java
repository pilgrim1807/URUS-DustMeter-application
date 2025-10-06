package mypackage;

import static org.junit.jupiter.api.Assertions.assertEquals;

import java.util.Arrays;
import java.util.Properties;

import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;

import org.apache.kafka.streams.Topology;
import org.apache.kafka.streams.TopologyTestDriver;
import org.apache.kafka.streams.test.ConsumerRecordFactory;
import org.apache.kafka.streams.test.OutputVerifier;
import org.apache.kafka.streams.StreamsConfig;
import org.apache.kafka.clients.producer.ProducerRecord;
import org.apache.kafka.common.serialization.Serdes;
import org.apache.kafka.common.serialization.StringDeserializer;

class LineSplitTest {

    TopologyTestDriver testDriver;
    ConsumerRecordFactory<String, String> recordFactory = new ConsumerRecordFactory<>(Serdes.String().serializer(),
            Serdes.String().serializer());

    @BeforeEach
    void beforeEach() {
        System.out.println("before setup()()(");

        var topo = LineSplit.getTopology();

        var props = new Properties();
        props.put(StreamsConfig.APPLICATION_ID_CONFIG, "streams-pipe");
        props.put(StreamsConfig.BOOTSTRAP_SERVERS_CONFIG, "localhost:9092");
        props.put(StreamsConfig.DEFAULT_KEY_SERDE_CLASS_CONFIG, Serdes.String().getClass());
        props.put(StreamsConfig.DEFAULT_VALUE_SERDE_CLASS_CONFIG, Serdes.String().getClass());

        testDriver = new TopologyTestDriver(topo, props);
    }

    @AfterEach
    void afterEach() {
        testDriver.close();
    }

    @Test
    @DisplayName("answer is 42")
    void getAnswer() {
        // JAVA10 test
        var x = LineSplit.getAnswer();
        assertEquals(42, x);
    }

    @Test
    void testTopoBasic() {
        testDriver.pipeInput(recordFactory.create("streams-plaintext-input", null, "abc xyz ccc"));

        for (var w : Arrays.asList("abc", "xyz", "ccc")) {
            var outputRecord = testDriver.readOutput("streams-line-split-out", new StringDeserializer(),
                    new StringDeserializer());
            OutputVerifier.compareValue(outputRecord, w);
        }
    }
}
