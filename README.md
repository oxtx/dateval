# dateval

A tiny example library for validating date/time strings with composable rules.

Install:

  go get github.com/oxtx/dateval/dateval

Basic usage:

  v := dateval.Builder().
      Rules(
          dateval.NotZero(),
          dateval.WithinPast(30*24*time.Hour),
      ).
      Options(
          dateval.WithNow(time.Now()),
      ).
      Compile()

  if err := v.Validate("2025-01-15T12:34:56Z"); err != nil {
      log.Fatal(err)
  }

Run tests:
  go test ./...

Run benchmarks:
  go test -bench=. -benchmem ./bench
