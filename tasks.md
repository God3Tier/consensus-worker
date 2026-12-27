# Workflow Engine — Project Roadmap

Build a small workflow engine that reads YAML, creates a task graph, and runs tasks across workers.

## Phase 1 — Define workflows

- [ ] Create a Go project.
- [ ] Define the workflow YAML format.
- [ ] Parse YAML into Go structs.
- [ ] Validate unique task IDs.
- [ ] Validate that dependencies exist.
- [ ] Detect circular dependencies.

**Done when:** Invalid workflows are rejected with clear errors.

## Phase 2 — Build the DAG

- [ ] Create a `DAG` type.
- [ ] Store each task as a graph node.
- [ ] Track each node's dependencies.
- [ ] Track each node's dependents.
- [ ] Build the graph from parsed YAML.
- [ ] Test simple and branching workflows.

**Done when:** A valid YAML workflow becomes a valid DAG.

## Phase 3 — Schedule tasks locally

- [ ] Track each task's state.
- [ ] Count unfinished dependencies.
- [ ] Add ready tasks to a queue.
- [ ] Use a worker pool with goroutines.
- [ ] Run independent tasks concurrently.
- [ ] Unlock dependent tasks when tasks finish.
- [ ] Handle task errors and cancellation.

**Done when:** A local workflow runs in dependency order, with independent tasks running in parallel.

## Phase 4 — Persist workflow state

- [ ] Add PostgreSQL to the project.
- [ ] Create workflow and task tables.
- [ ] Save workflow definitions.
- [ ] Save task status and attempt counts.
- [ ] Record task start and finish times.
- [ ] Load unfinished workflows after restart.

**Done when:** Restarting the coordinator does not erase workflow progress.

## Phase 5 — Add remote workers

- [ ] Define a worker communication protocol.
- [ ] Add worker registration.
- [ ] Send tasks to workers over gRPC.
- [ ] Return task results to the coordinator.
- [ ] Track worker availability.
- [ ] Add task leases and heartbeats.
- [ ] Reassign tasks when a worker disappears.

**Done when:** Tasks can run on separate worker processes.

## Phase 6 — Add message delivery

- [ ] Introduce NATS JetStream.
- [ ] Publish task messages.
- [ ] Let workers consume task messages.
- [ ] Acknowledge completed messages.
- [ ] Retry messages that are not acknowledged.
- [ ] Add a transactional outbox in PostgreSQL.

**Done when:** Temporary worker or network failures do not silently lose tasks.

## Phase 7 — Isolate task execution

- [ ] Define a standard task input and output format.
- [ ] Run tasks in Docker containers.
- [ ] Set CPU and memory limits.
- [ ] Capture task output and errors.
- [ ] Add execution timeouts.
- [ ] Build a Rust worker agent if it offers a useful learning goal.

**Done when:** Different task runtimes can execute in isolated environments.

## Phase 8 — Add observability

- [ ] Expose Prometheus metrics.
- [ ] Track task duration and failure rate.
- [ ] Track queue wait time.
- [ ] Track worker health and capacity.
- [ ] Create a Grafana dashboard.
- [ ] Add structured logs with workflow and task IDs.

**Done when:** You can see what the engine is doing and where it is slowing down.

## Phase 9 — Build a CLI

- [ ] Add `workflow submit <file>`.
- [ ] Add `workflow status <id>`.
- [ ] Add `workflow tasks <id>`.
- [ ] Add `workflow cancel <id>`.
- [ ] Add `workflow workers`.
- [ ] Show useful errors and command help.

**Done when:** The engine can be operated without manually calling its API.

## Final reliability tests

- [ ] Run a workflow with branching dependencies.
- [ ] Run multiple tasks at the same time.
- [ ] Kill a worker while it is running a task.
- [ ] Restart the coordinator during a workflow.
- [ ] Confirm unfinished work is recovered safely.
- [ ] Test retries and duplicate task delivery.
- [ ] Check that task side effects are idempotent.

## Keep the scope manageable

- Start with **Go only** and local execution.
- Add PostgreSQL before adding distributed workers.
- Add gRPC or NATS when the local scheduler works; you do not need both on day one.
- Add Rust and Docker later. They are extensions, not prerequisites.
- Aim for one small completed task at a time.
