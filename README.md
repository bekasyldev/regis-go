# Redis-compatible server in Go


## Why I'm building this
There a few reasons. The main reasons I guess it is I am curios about networking and it is fun project :). So it will help me improve my knowledge not only in golang also in networking and redis which is popular choice for backend development

### Journey logs

## Resource sources
https://beej.us/guide/bgnet/ Beej's Guide to Network Programming
https://redis.io/docs/latest/develop/reference/protocol-spec/ Redis serialization protocol specification
https://youtube.com/playlist?list=PLIhvC56v63IJVXv0GJcl9vO5Z6znCVb1P&si=RLb1Ndnsl_nfG9ZS Youtube playlist of lessons to understand networking


# Implementing commands

syntax: PING [message]
message is optional

- Used for testing if connection live or not. 
- Measuring latency.

## RESP data types and encoding forms
1. Simple strings format:
`+<string></string>\r\n`

2. Bulk strings encodes in the following way:
`$<length>\r\n<data>\r\n`