# Level 1: filters

`Find(txs, f)` returns the transactions that match every filter set in `f`, in the order they have in `txs`.

- `User` and `Currency` must be equal to the transaction's. An empty string means no filter.
- `From` and `To` limit `Time`, and both ends are included. A 0 means no filter.

The zero `Filter` matches everything. When nothing matches, the result is empty.
