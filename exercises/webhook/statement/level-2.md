# Level 2: old requests

Answer `401` when the timestamp is more than 5 minutes away from `now()`, in the past or in the future, even if the signature is right. Use the `now` function given to `Handler` as the current time.
