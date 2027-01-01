# Historical sharded plans

Earlier workspaces may contain a `sharded-v1` index and separate architecture,
delivery, invariant and task files. Preserve those records when resuming work.
Read the index to locate the relevant task and its evidence, then compare the
remaining work with the repository's actual state.

Use [plan](../skills/plan/SKILL.md) for a current task sequence and keep useful
decisions in the existing workspace. The user can explicitly choose
[analyze](../skills/analyze/SKILL.md) to investigate unresolved scope, contracts
and consumers. An analysis-only request
ends with its findings. Continue implementation only within the user's
authorized endpoint.

Historical shard validators, execution contracts, dispatch packets and gate
nonces are retired. They do not authorize writes or add prerequisites to a
current task. The original format remains available in
[Git history](https://github.com/valianx/team-harness/blob/bcad7b609c78f2fd29913de89374c200bf94db52/docs/plan-shards.md).
