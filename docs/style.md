# Repository Style Notes

Here are some general notes on the coding style we use in the repository.

We use `go fmt` to format the code in our repository.
You can use [`scripts/format_code.sh`](/scripts/format_code.sh) to quickly format all the repo's Go code.

Aside from `go fmt`, here are some general guidelines to follow:

 - Separate adjacent conditionals with a blank line.
   - Note that this is not for the branches of the same condition (e.g., `if` and `else`),
     but two separate conditions (e.g., `if` and `if`).
 - Put parentheses around the operands of binary logical operators, e.g., `(a == nil) || b.isValid()`.
 - Put spaces around binary operators, restructure the expression if the formatter removes them.
 - Generally name receivers `this`, and avoid one letter variable names (except `i`, `j`, and generic types).
 - Keep lists of routes in lexicographic order.
 - Comments should be complete sentences or Title Case.
   They describe the code as it is now, not what it used to be or the bug that was fixed.
 - Do not remove existing comments that are still accurate.
