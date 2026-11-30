# Security policy

## Report a vulnerability

Do not open a public issue, discussion or pull request for a vulnerability.

Use GitHub private vulnerability reporting for this repository:

1. Open <https://github.com/platform-kit-org/kit/security/advisories/new>.
   You can also go to the **Security** tab and select **Report a vulnerability**.
2. Describe the problem, the affected commit, and the steps to reproduce it.
3. Say what an attacker needs.

Only the maintainers can read the report. The discussion and the fix stay
private until an advisory is published.

Do not include real addresses, passwords, serial numbers or other site data.
Use example values.

## What to expect

This project is experimental and has no guaranteed response time. The
maintainers answer in the private report.

## Supported versions

There is no release. Fixes go to the `main` branch only.

## Scope

kit holds no secrets and runs no service. Reports on these subjects are in
scope:

- A fault in a Go package that makes a component that uses it unsafe.
- A fault in the docs system that lets the content of a page run a script in
  the browser of a reader.
- A fault in the harness or in a workflow that lets a pull request change
  what a repository builds or publishes.

A vulnerability of one component goes to the repository of that component.
