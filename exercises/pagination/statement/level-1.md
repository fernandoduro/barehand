# Level 1: bad input and the caller's data

`List(all, cursor, limit)` lists transactions newest first, one page at a time. `Page.Items` holds at most `limit` transactions, and `Page.Next` is the cursor to pass in to get the following page. An empty `cursor` asks for the first page.

The code already exists and it has bugs. At this level:

- A cursor that cannot be read returns `ErrBadCursor` (checked with `errors.Is`), for example `%%%`, which is not base64, or the base64 of `hello`.
- A `limit` of 0 or less returns an error.
- `List` must not change the caller's slice, including the order of its items.
