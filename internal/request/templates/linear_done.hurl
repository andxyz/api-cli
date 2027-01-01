POST https://api.linear.app/graphql
Authorization: <% secret "linear/api-key" %>

```graphql
query DoneIssues<% if .Project %>($project: String!)<% end %> {
  projects(
    first: 20
    orderBy: updatedAt
    filter: {
      <% if .Project %>name: { eq: $project }<% end %>
      issues: { some: { state: { type: { eq: "completed" } } } }
    }
  ) {
    nodes {
      project: name
      issues(first: 50, orderBy: updatedAt, filter: { state: { type: { eq: "completed" } } }) {
        nodes {
          identifier
          title
          url
          completedAt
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
