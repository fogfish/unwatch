# Contract: synthesised infrastructure

What the template of a stack holds for one call of `iac.New`. The tests check it with the `assertions` package of CDK.

## Always

**DynamoDB table**

| Property | Value |
| --- | --- |
| partition key | `prefix`, S |
| sort key | `suffix`, S |
| TTL | attribute `t`, enabled |
| billing | on demand |
| stream | `OLD_IMAGE` |
| secondary indexes | none |
| name | absent, or `Props.TableName` |
| deletion and replacement policy | `Retain`, or that of `Props.RemovalPolicy` |

## With at least two archives

**Lambda function**

| Property | Value |
| --- | --- |
| source | module `github.com/fogfish/unwatch`, program `internal/cmd/consolidator`, built by scud |
| name | unique in the app for each construct, at most 64 characters |
| environment | exactly `UNWATCH_TABLE`, `UNWATCH_ARCHIVES` and `UNWATCH_SCHEMA` ([data-model.md](../data-model.md)) |
| timeout, memory | 60 s, 256 MB |

**Event source mapping**

| Property | Value |
| --- | --- |
| source | the stream of the table |
| starting position | `TRIM_HORIZON` |
| response types | `ReportBatchItemFailures` |
| split of a failed batch | on |
| batch size | 100 |
| retries | 10 |
| maximum record age | 43,200 s |
| on-failure destination | the failure bucket |
| metrics | absent, or `EventCount` with `Props.Alarm` |

Its one filter, for the default archives:

```json
{"eventName": ["REMOVE"],
 "userIdentity": {"type": ["Service"], "principalId": ["dynamodb.amazonaws.com"]},
 "dynamodb": {"Keys": {"suffix": {"S": [{"prefix": "0"}, {"prefix": "1"}]}}}}
```

`suffix` is the sort key, and `prefix` here is the operator of the filter. There is one operator for each archive but the last of the list, with the id as its character in the sort key. For the archives 7, 12 and 3, in this order, they are `7` and `c`.

**Failure bucket**: all public access blocked, encrypted with keys of S3, requests without TLS denied, the same removal policy as the table. With `DESTROY` it must be empty before the stack is deleted.

**Permissions of the function**

| Action | Resource |
| --- | --- |
| `dynamodb:UpdateItem` | the table |
| reading a stream | the stream of the table |
| writing an object, and listing | the failure bucket |
| writing logs | its log group |

## With `Props.Alarm` and at least two archives

One CloudWatch alarm on `OnFailureDestinationDeliveredEventCount` + `DroppedEventCount` of the mapping: namespace `AWS/Lambda`, dimension `EventSourceMappingUUID`, sum over 5 minutes, at least 1 in 1 period, missing data is not breaching. It has no action.

## Grants

| Call | Statement in the policy of the grantee |
| --- | --- |
| `GrantWrite` | `dynamodb:UpdateItem` on the ARN of the table |
| `GrantRead` | `dynamodb:Query` on the ARN of the table |

## The example app

`iac/example`, started by its `cdk.json`, synthesises one stack with the construct and the function `lambda/example`. The function has `GrantWrite` and the name of the table in the variable `TABLE`, which only this example knows.
