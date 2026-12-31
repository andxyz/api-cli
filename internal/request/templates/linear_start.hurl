POST https://api.linear.app/graphql
Authorization: <% secret "linear/api-key" %>

```graphql
query Issue($issue: String!) {
  issue(id: $issue) {
    identifier
    title
    url
    branchName
    description
    state { name }
    project { name }
  }
}

variables {
  "issue": "{{issue}}"
}
```

HTTP *
[Asserts]
jsonpath "$.errors[0].message" not exists # on failure, hurl prints the message
status == 200
