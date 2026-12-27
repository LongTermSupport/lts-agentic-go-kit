## 04:06 · decision · — — the closed-stdout tests take their own descriptors

The closed-stdout tests change form: they take descriptors they own through two unexported functions instead of changing fd 1 and fd 2 of the test process, and the plan says the cause of the one runner's failure is not named. The detector for the class is Plan 00006, the next unit; the verdicts per descriptor kind, the guard for a test started with stdout closed and the lint-before-readers route are written into the plan.
