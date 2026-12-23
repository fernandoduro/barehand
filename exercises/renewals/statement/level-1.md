# Level 1: the next renewals

A subscription renews every month, on the day of the month it started. `Renewals(start, count)` returns its first `count` renewal dates, in order. The start date itself is not a renewal.

Dates are valid strings of the form `YYYY-MM-DD`. `count` is 0 or more.

Some months are too short. A subscription that started on the 31st renews on the last day of a shorter month, then goes back to the 31st as soon as a month has one:

- `Renewals("2026-01-31", 3)` gives `2026-02-28`, `2026-03-31` and `2026-04-30`.

In PHP the function is `renewals($start, $count)`.
