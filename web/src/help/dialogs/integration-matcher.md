---
form: src/components/IntegrationMatcherForm.vue
---

# Edit Matcher

A matcher is a condition on the incoming request. A request that passes the authorization of the
integration starts a run only when every one of the run's matchers holds, so one endpoint URL can
serve several runs.

A run without matchers never starts. To start it on every request its integration lets through, add
a matcher with **Match on** set to **Always**.

## Name {#integrationMatcherForm-name}

The name the matcher is listed under on the page of the integration. It does not change what the
matcher checks. The field is required.

## Match on {#integrationMatcherForm-matchType}

The part of the request the matcher reads:

- **Header**: the value of a request header.
- **Body**: the body of the request.
- **Always**: any request. The matcher reads nothing; use it for a run that starts on every request
  its integration lets through.

## Body Data Format {#integrationMatcherForm-bodyDataType}

Shown when **Match on** is **Body**.

How the body is read:

- **JSON**: the body is parsed as JSON, and **Key** is the path to one value in it.
- **String**: the whole body is compared as text, and **Key** is not used.

## Key {#integrationMatcherForm-key}

Not shown when **Match on** is **Always**.

What to read from the request. The field is required.

- For **Header**: the name of the header, for example `X-GitHub-Event`. The case does not
  matter.
- For **Body** in **JSON**: the path to the value, its parts joined by dots; an item of an array
  is written as `.[0]`, for example `repository.full_name` or `commits.[0].id`.
- For **Body** in **String**: not used, but the form needs a value; type anything.

## Comparison Method {#integrationMatcherForm-method}

Not shown when **Match on** is **Always**.

How the value read from the request is compared with **Value**:

- **==**: the two are equal.
- **!=**: the two differ. A header or a key the request lacks counts as different.
- **Contains**: the value read from the request contains **Value**.

## Value {#integrationMatcherForm-value}

Not shown when **Match on** is **Always**.

The text to compare with, for example `push` or `refs/heads/main`. The comparison is exact and
case-sensitive. A number or a boolean of the JSON body is compared in its text form: `42`,
`true`. The field is required.
