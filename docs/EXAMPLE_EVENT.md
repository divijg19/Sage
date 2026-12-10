## Example Event

Entries are stored as JSON in the `data` column. `seq` is assigned by the store
and is not part of the payload:

```json
{
  "id": "5ac208ce-8802-4bcb-b76b-ce6bbc9d72d7",
  "timestamp": "2026-12-10T13:21:33.42652772+05:30",
  "project": "nargis",
  "kind": "decision",
  "title": "Use Postgres instead of Redis",
  "tags": ["backend", "storage"],
  "content": "Switched from Redis to Postgres due to durability and query needs."
}
```

Git hook entries use a deterministic ID (`git:<repo-hash>:<commit-sha>`) and add
metadata such as `sha`, `branch`, `author_name` and `commit_time`.
