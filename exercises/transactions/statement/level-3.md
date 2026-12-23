# Level 3: duplicates

`Duplicates(txs, window)` returns the IDs of the duplicate transactions, oldest first. `txs` is in no particular order.

A transaction is a duplicate when an earlier one has the same `User`, `Currency` and `Amount`, and the most recent of those is at most `window` seconds before it (exactly `window` counts). The most recent one counts even if it is itself a duplicate: with a window of 60, identical transactions at times 0, 60 and 120 make the last two duplicates.

With no transactions, the result is empty.
