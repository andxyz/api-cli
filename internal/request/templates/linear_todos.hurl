POST https://api.linear.app/graphql
Authorization: <% secret "linear/api-key" %>

```graphql
query ProjectTodoIssues($project: String!) {
  issues(
    filter: {
      project: { name: { eq: $project } }
      state: { name: { eq: "Todo" } }
    }
  ) {
    nodes {
      identifier
      url
    }
  }
}

variables {
  "project": "{{project}}"
}
```

HTTP *
[Asserts]
jsonpath "$.errors[0].message" not exists # on failure, hurl prints the message
status == 200
