# Redis-compatible server in Go

A mini version of Redis server written in Go using only the standard library. It is an in-memory key-value store that works over TCP and replies in the Redis protocol (RESP).

## Why I'm building this
I'm curious about networking, and this is a fun way to learn it. It also helps me get better at Go and understand how Redis works on the inside.


# Implementing commands
1. PING
syntax: PING [message]
message is optional
returns: simple string and bulk string

- Used for testing if connection live or not. 
- Measuring latency.

2. ECHO
syntax: ECHO [message]
message is required
returns: bulk string

- Used for testing if string message through the connection unchanged 

3. GET 
syntax: GET [key]
key is required
returns: bulk string or nil

- Used to get value that stored in redis

4. SET [key] [value] [EX seconds | PX milliseconds | NX | XX]
key and value is required and EX, PX optional
returns: simple string(OK) or errors
Options:
- `EX` / `PX`: expire the key after the given seconds / milliseconds
- `NX`: set only if the key does not exist
- `XX`: set only if the key already exists

5. DEL 
syntax: GET [keys]
keys is required or can be only key
returns number of keys that was deleted

6. EXISTS
syntax: GET [keys]
keys is required or can be only key
returns number of keys that exists



## RESP data types and encoding forms
1. Simple strings format:
`+<string>\r\n`

2. Bulk strings encodes in the following way:
`$<length>\r\n<data>\r\n`

3. Error format:
`-ERR <error>\r\n`

4. Integer format:
`:[<+|->]<value>\r\n`
An optional plus (+) or minus (-) as the sign.

## Design decisions
**Two kinds of expiration.** Reads treat an expired key as missing, so clients never see old data. But a key that is never read again would stay in memory forever, so a background goroutine also removes all expired keys once a minute.

**One map with a read-write lock.** Each connection has its own goroutine, and they all share one map. `sync.RWMutex` lets many reads run at the same time, while writes get exclusive access.

**Cleanup scans every key.** This is simple, but it holds the lock during the scan, so a very large store would pause. Real Redis checks a small random sample of keys instead.

## Project structure

```
cmd/              entry point and shutdown
internal/server/  TCP connections and command handling
internal/resp/    RESP reply encoding
internal/store/   key-value store and expiration
```


## Resource sources
https://beej.us/guide/bgnet/ Beej's Guide to Network Programming
https://redis.io/docs/latest/develop/reference/protocol-spec/ Redis serialization protocol specification
https://youtube.com/playlist?list=PLIhvC56v63IJVXv0GJcl9vO5Z6znCVb1P&si=RLb1Ndnsl_nfG9ZS Youtube playlist of lessons to understand networking