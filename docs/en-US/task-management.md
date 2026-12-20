# Batch Task Management

[Chinese](../zh-CN/task-management.md)

On 2026-11-14, Task Management restored the batch queue logic and UI from v1.8.0, reverting the subsequent goal task and unified list changes. The old deep assessment implementation remains removed, and upstream PR #383 remains closed; the new standalone [deep assessments](deep-assessments.md) section uses its own APIs and persistent scheduling, while batch queue behavior remains unchanged.

## Usage

1. Open "Task Management → New Task" and enter one task per line; you can configure the title, project, role, agent mode, tool approval, and concurrency.
2. Choose manual execution or Cron-scheduled execution; whether to run immediately is determined by the option in the creation dialog.
3. The queue list supports status filtering, keyword search, and pagination. By default, each page shows 10 queues, and you can switch to 20, 50, or 100.
4. Click a queue to open the details dialog and view subtask status, results, and conversations; available actions include start, pause, resume, rerun, and adding or editing subtasks, depending on the queue status.

This executes task lists provided by the user; it no longer provides separate goal planning, acceptance, budget, or supplementary direction controllers.

## Data and compatibility

- Retains existing batch tasks, scheduled configurations, subtask results, and execution sessions; continues to use the `/api/batch-tasks` API.
- Reverts the `/api/tasks` unified list and the `/api/long-tasks` API, along with related permission resources and the execution engine.
- The rollback does not delete existing goal task or deep assessment history tables, nor convert them into batch queues, and does not continue running tasks in them. When you need to read this history, use the corresponding historical version and database backup.
- This change only modifies the development source code and syncs it to the personal repository; runtime environments must be updated separately, as source rollback does not mean it has been deployed.

## Verification scope

Use isolated data to verify creation, filtering, pagination, and detail operations on the original page, and run the existing Go and frontend regressions. Real models will not be called and real targets will not be started for testing.
