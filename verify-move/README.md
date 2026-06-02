# verify-move

Verify that a `git diff` is a pure "move" operation — content removed from one location and added to another with zero modifications.

## Use case

When refactoring config files, you often move blocks of code between sections. This tool reads a unified diff from stdin (via pipe) and checks that every block of removed lines (`-`) has an identical block of added lines (`+`) elsewhere in the diff.

If all blocks match exactly (same lines, same order, same whitespace), the diff is a pure move and the tool exits `0`. Otherwise it reports the specific unmatched blocks on stderr and exits `1`.

## Usage

```sh
# Check a specific commit
git show <commit> -- <file> | verify-move

# Check uncommitted changes
git diff | verify-move

# Check staged changes
git diff --cached | verify-move

# Check working tree for a single file
git diff -- <file> | verify-move
```

## Example

```
$ git show abc123 -- config.nix | verify-move
OK: all blocks are pure moves (no content modified)

$ git show def456 -- config.nix | verify-move
UNMATCHED removed block at line 42 (3 lines):
  -  old-option = true;
  -  another-option = "old";
  -  third-option = 1;
UNMATCHED added block at line 87 (3 lines):
  +  new-option = true;
  +  another-option = "new";
  +  third-option = 2;
FAIL: some blocks are not pure moves
```
