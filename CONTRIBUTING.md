# Contributing to Tribunal

Start from `dev` and open the pull request against `dev`. The maintainers
promote `dev` to `test` and `test` to `main` after review and native CI.

Use Go 1.27. Before submitting:

~~~sh
go test ./...
go vet ./...
~~~

A change to a review rule should include a small source fixture that triggers
it and a nearby case that shouldn't. Explain what the check establishes, what
it leaves uncertain, and how to reproduce the result. Use synthetic fixtures;
do not include production code, credentials, or customer data.

Keep files at or below 500 lines and split by responsibility. The source
headers identify the Tribunal contributors and Indrit Zeqiri as project author.
