# Runbook: partition-missing

## Symptoms
- Errors inserting into partitioned tables.
- Logs mention missing partition for current month.

## Impact
- Writes to affected table fail.

## Checks
- List partitions for the table.
- Check partition creation job logs.

## Actions
1. Create the missing partition manually.
2. Re-run the partition maintenance job.
3. Verify inserts succeed.

## Verify recovery
- New rows insert without error.
- Partition job runs on schedule.