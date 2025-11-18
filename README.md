# Notification Service with Rate Limit

This is the implementation of a Notification Service with a Rate Limit policy.

I used the [Token Bucket Algorithm](https://en.wikipedia.org/wiki/Token_bucket) for Rate Limiting.

The Rate Limit Rules are customizable. It just need a `MaxCount` and a
`WindowDuration`, in fact defining amount of notifications allowed to be sent
in that time window.

**NOTE**: when the limit is reached, new notifications are ignored (and lost),
until "the bucket is refilled" with at least one token.

## Source Code

The actual code is in the `pkg/` directory:

```
pkg
├── notification_service.go
├── notification_service_test.go
└── token_bucket.go
```

### Tests

The tests in `notification_service_test.go` address some scenarios:

- with rate limit rules (which means, no rate limiting at all)
- some notifications being rejected due to rate limit rules
- being able to send a new notification after the limit is reached but enough time has passed

You can use `make test` to run the tests.

### Implementation

The `notification_service.go` file contains the service that triggers notification
sender, the rate limit rules and a collection (Map) of "token buckets" used by
each user+notificationType combination.

The `token_bucket.go` file was created to extract such logic from the notification
service.

The commit history tells a good story about the evolution of this project.

## Original Requirements

> We have a Notification system that sends out notifications of various
> types (status update, daily news, project invitations, etc).
> We need to protect recipients from getting too many emails, either due
> to system errors or due to abuse, so let’s limit the number of notifications
> sent to them by implementing a rate-limited version of a notification service.
>
> Some sample notification types and rate limit rules, e.g.:
>
> - Status: not more than 2 per minute for each recipient
> - News: not more than 1 per day for each recipient
> - Marketing: not more than 3 per hour for each recipient
>
> These are just samples, the system might have several rate limit rules!

From the text I extracted these requirements:

- The limits are based on notification type and recipient (userID)
- The system must reject (discard) notifications that are over the limit
- The system might have several rate limit rules (must be customizable)
