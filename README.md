# Redis-compatible server in Go


## Why I'm building this
There a few reasons. The main reasons I guess it is I am curios about networking and it is fun project :). So it will help me improve my knowledge not only in golang also in networking and redis which is popular choice for backend development

### Journey logs

## Resource sources
https://beej.us/guide/bgnet/ Beej's Guide to Network Programming
https://redis.io/docs/latest/develop/reference/protocol-spec/ Redis serialization protocol specification
https://youtube.com/playlist?list=PLIhvC56v63IJVXv0GJcl9vO5Z6znCVb1P&si=RLb1Ndnsl_nfG9ZS Youtube playlist of lessons to understand networking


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



## RESP data types and encoding forms
1. Simple strings format:
`+<string>\r\n`

2. Bulk strings encodes in the following way:
`$<length>\r\n<data>\r\n`

3. Error format:
`-ERR <error>\r\n`

4. Integer format:
:[<+|->]<value>\r\n
An optional plus (+) or minus (-) as the sign.

## Design decisions
I added feature of `active expiration` which cleanup data that stays in store and never read again. Which is prevent memory leak.
So I have 2 expiration one is lazy another action. 