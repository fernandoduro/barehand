# Level 2: pages

`FindPage(txs, f, cursor, limit)` runs the same search and returns it one page at a time, oldest first; transactions with the same `Time` are ordered by `ID`, lowest first.

- A page holds at most `limit` matching transactions. Every page but the last is full.
- `next` is the cursor for the following page, and `""` on the last page. When the matches fill the pages exactly, the last full page already has `next == ""`: there is no extra empty page.
- An empty `cursor` asks for the first page. You choose what the other cursors look like. Following them, with the same transactions and filter, returns every match exactly once.
- A cursor that cannot be read, such as `???`, returns an error, and so does a `limit` below 1.
- The caller's `txs` must not change, including its order.
