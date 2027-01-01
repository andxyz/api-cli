POST https://api.linear.app/graphql
Authorization: <% secret "linear/api-key" %>

```graphql
query ProjectsOfIssues($ids: [ID!]!) {
  issues(filter: { id: { in: $ids } }) {
    nodes {
      identifier
      project { name }
    }
  }
}

variables {
  "ids": [<% range $i, $_ := .IDs %><% if $i %>, <% end %>"{{id<% $i %>}}"<% end %>]
}
```

HTTP *
[Asserts]
jsonpath "$.errors[0].message" not exists # on failure, hurl prints the message
status == 200
