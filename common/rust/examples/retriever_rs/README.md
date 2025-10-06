Run it with


1 – create keyspace

```cql
CREATE KEYSPACE sessions_ks WITH replication = { 'class' : 'SimpleStrategy', 'replication_factor' : 1 };
```

2 – create table

```cql
CREATE TABLE sessions_ks.sessions (
    subject_id TEXT,
    start TIMESTAMP,
    end TIMESTAMP,

    PRIMARY KEY((subject_id), start, end)
);
```

3 – insert some data

```cql
INSERT INTO sessions_ks.sessions (subject_id, start, end) VALUES ('somebody147', 100, 200);
```

4 – run the app

```bash
RUST_LOG=info APP_SCYLLA_HOST="scylladb:9042"bazel run //common/rust/examples/retriever_rs
```

5 – see the result

```bash
curl localhost:3000/sessions/somebody147
```
