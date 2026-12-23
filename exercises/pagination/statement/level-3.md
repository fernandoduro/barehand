# Level 3: items with the same time

Several transactions can have the same `CreatedAt`. The order is newest first and, for the same time, highest `ID` first.

Following `Next` from the first page until it is empty must return every transaction exactly once, in that order, for any `limit`. Each call may receive a newly built slice with the same transactions.
