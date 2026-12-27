The producer closes jobs when it finishes sending books or when the context is canceled. The coordinator waits for all workers before closing results. The mutex protects the shared counter while a worker runs total++. A worker can stop waiting to send a result when ctx.Done() closes, and its loop over jobs ends once that channel is closed and empty.

## Run outputs

### Normal run

```text
sequential: 325
channels: 325 <nil>
mutex: 325
all equal: true
```

### Intentional data race

```text
==================
WARNING: DATA RACE
Read at 0x00c0001ddf58 by goroutine 8:
  main.countRacy.func1()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:32 +0xe8
  main.countRacy.gowrap1()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:35 +0x50

Previous write at 0x00c0001ddf58 by goroutine 10:
  main.countRacy.func1()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:32 +0xf8
  main.countRacy.gowrap1()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:35 +0x50

Goroutine 8 (running) created at:
  main.countRacy()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:27 +0xb4
  main.main()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:52 +0x138

Goroutine 10 (finished) created at:
  main.countRacy()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:27 +0xb4
  main.main()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:52 +0x138
==================
==================
WARNING: DATA RACE
Write at 0x00c0001ddf58 by goroutine 8:
  main.countRacy.func1()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:32 +0xf8
  main.countRacy.gowrap1()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:35 +0x50

Previous write at 0x00c0001ddf58 by goroutine 9:
  main.countRacy.func1()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:32 +0xf8
  main.countRacy.gowrap1()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:35 +0x50

Goroutine 8 (running) created at:
  main.countRacy()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:27 +0xb4
  main.main()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:52 +0x138

Goroutine 9 (finished) created at:
  main.countRacy()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:27 +0xb4
  main.main()
      /Users/inalesetaiuly/Documents/ap1-go/week03/main.go:52 +0x138
==================
racy: 250
Found 2 data race(s)
exit status 66
```

### Cancellation

```text
counted before stop: 0
error: context canceled
all workers exited: true
```
