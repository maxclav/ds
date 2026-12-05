# Security Policy

## Reporting a vulnerability

Please report suspected vulnerabilities privately through GitHub's
[security advisory form](https://github.com/maxclav/ds/security/advisories/new)
rather than opening a public issue. If that form is unavailable, email
maximeleclavel@gmail.com instead. Expect an initial response within a few days.

## Notes

This is a dependency-free library, so the entire attack surface is the code in
this repository. Except for the `concurrent` package, the collections are not
safe for concurrent use; synchronize shared access yourself.
