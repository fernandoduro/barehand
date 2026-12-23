# Level 3: concurrency

Many goroutines call `Allow` at the same time, also for the same key. No token may be given twice: with a clock that does not move and a `burst` of 50, exactly 50 of 200 simultaneous requests for one key pass.
