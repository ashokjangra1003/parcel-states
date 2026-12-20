# Parcel States

Validate carrier event sequences and report the latest shipment state.

**Go 1.22+** · Standard library · Finite state machines

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a repeated pickup scan. To try your own data, send one JSON object to standard input.

```json
{"events":["packed","shipped","shipped","delivered"]}
```

The result is written to standard output.

```json
"delivered"
```

## How it works

Start at created. A shipment can be cancelled before pickup, delivered after dispatch or returned after delivery. Consecutive duplicate scans are harmless. The first illegal transition stops processing.

Read [the implementation](track.go) and [the test cases](track_test.go) together. The tests also cover a cancellation and an early delivery. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Introduce failed delivery attempts and a retry limit.
