# Level 4: old cursors

Users still hold cursors made by the old version of `List`, which saved only a time: the URL-safe base64 (`base64.URLEncoding`) of the Unix time in nanoseconds, written in decimal. `MjAwMDAwMDAwMA==` is the old cursor for 2 seconds after the epoch (`2000000000`).

Such a cursor must still work, with its old meaning: the page holds only transactions strictly older than that time.

Everything from the earlier levels still applies.
