# Which copy won each package

Compared by file checksum. "Original" is the repository the plumbing was written in; "second" is
the repository that took a copy of it.

| Package       | Result                         | Copy taken        | Why                                                                                                                                                                                                                         |
| ------------- | ------------------------------ | ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `proc`        | differ                         | original          | its Cancel reaps the whole process tree (nested groups and sessions); the second kills only the group                                                                                                                       |
| `emit`        | identical                      | either            |                                                                                                                                                                                                                             |
| `rootargs`    | identical                      | either            |                                                                                                                                                                                                                             |
| `rootpath`    | identical                      | either            |                                                                                                                                                                                                                             |
| `cmdmain`     | source identical, test differs | original          |                                                                                                                                                                                                                             |
| `cmdmaintest` | differ                         | original          | follows `proc`                                                                                                                                                                                                              |
| `qatrees`     | differ                         | second            | exports `Excluded`, which discovery needs; the table file is now a parameter and the table remembers its source                                                                                                             |
| `discovery`   | differ                         | second, extended  | the original carried lists of one repository (playbooks, helper tests, plan tests) and a `--scripts` flag; those become `Env.Extra` and stay with their repository; `Finder`, `Listing` and `FileUnder` are exported for it |
| `lxcattach`   | differ                         | not published yet | a gate rule for one repository's shell; its inputs are not yet parameters                                                                                                                                                   |
| `nokill`      | differ                         | not published     | names one repository's directories and files                                                                                                                                                                                |

Install-specific wording (issue numbers, plan labels in comments, repository names) was removed
from the published copies.
