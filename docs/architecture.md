# Architecture

`internal/analyticsengine` is a deterministic, in-memory Go analytics package for government service-case records. `Analyze` validates its input, then returns caseload status counts, completion rate, SLA compliance, average resolution time, and chronological monthly intake/completion totals.

## Metric definitions

- **Caseload:** total cases, grouped as open, in progress, or completed.
- **Completion rate:** completed cases divided by all cases, expressed as a percentage; zero when no cases are supplied.
- **SLA compliance:** on-time cases divided by SLA-eligible cases. Completed cases are eligible, and unresolved cases become eligible only after their due date. A completion on the due date is on time. The percentage is zero when no cases are eligible.
- **Average resolution:** mean elapsed days between intake and completion, over completed cases only.
- **Monthly trends:** intake month is based on `ReceivedAt`; completion month is based on `CompletedAt`, both normalized to UTC.

Case IDs must be unique; intake and due dates are required; status must agree with presence of a completion timestamp; and completion cannot predate intake. Invalid data returns an error wrapping `ErrInvalidCase`. The package does not access databases or handle personally identifiable information.