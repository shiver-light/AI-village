# Goal Task Execution & Evidence

1. **Scheduling**: `goals.Manager.CandidateActionsForAgent` filters tasks by status, met dependencies, cooldowns, valid map locations, and blocked-location cooldowns, computing:
   `GoalContribution = (0.45 + weight * BaseImportance * Commitment * ProgressFactor * ExpectedSuccessProbability) * ContextFit`.
2. **Execution & Interruption**: `behavior.Action` tracks `TaskID`, `GoalID`, `ArriveTime`, and `EndTime`. If interrupted by urgent needs (`StatusCancelled`), only `EffectiveWorkDuration` is recorded without completing the task.
3. **Evidence & Novelty**: `OnActionProgressOrComplete` deduplicates by `ActionInstanceID` and enforces location novelty for `new_location_discovered`.
4. **Blocked Handling**: Unreachable or closed locations trigger `MarkLocationBlocked` with `RetryBlockedAfterSeconds` cooldown so agents never spin in infinite retry loops.
