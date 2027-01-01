POST https://api.linear.app/graphql
Authorization: <% secret "linear/api-key" %>

```graphql
query ActiveIssues<% if .Project %>($project: String!)<% end %> {
  projects(
    first: 20
    orderBy: updatedAt
    filter: {
      <% if .Project %>name: { eq: $project }<% end %>
      issues: { some: { state: { type: { eq: "started" } } } }
    }
  ) {
    nodes {
      project: name
      issues(first: 50, orderBy: updatedAt, filter: { state: { type: { eq: "started" } } }) {
        nodes {
          identifier
          title
          url
          branchName
          state { name }
          statusChangedAt: stateHistory(last: 1) { nodes { startedAt } }
        }
      }
    }
  }
}
<% if .Project %>
variables {
  "project": "{{project}}"
}
<% end %>```

HTTP *
[Asserts]
jsonpath "$.errors[0].message" not exists # on failure, hurl prints the message
status == 200
