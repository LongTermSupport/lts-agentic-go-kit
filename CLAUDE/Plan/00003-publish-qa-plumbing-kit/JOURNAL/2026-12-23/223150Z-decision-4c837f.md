## 22:31 · decision · — — Publish the four packages with no process start, hold the process seam

The gate on the merged branch passes every stage except one finding: gosec G204 at
qakit/proc/proc.go:74, the exec of the process seam. The project record is capped at one entry
(execx G204) and a second needs the owner. Building proc on execx does not fit: execx has no
whole-tree kill through /proc, no merged output order and no leftover report, so execx would have
to grow first. The branch therefore publishes emit, rootargs, rootpath and qatrees (no process
start) and holds proc, cmdmain, cmdmaintest and discovery; their code is in the branch history at
b467490. Task 1.2b records what the held part waits on.
