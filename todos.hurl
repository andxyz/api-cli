POST https://api.linear.app/graphql
Authorization: {{api_key}}
Content-Type: application/json

```graphql
query ProjectTodoIssues {
  issues(
    filter: {
      project: { name: { eq: "{{project_name}}" } }
      state: { name: { eq: "Todo" } }
    }
  ) {
    nodes {
      id
      identifier
      title
      priority
      url
      state {
        name
      }
      project {
        id
        name
      }
      assignee {
        name
      }
    }
  }
}
```
