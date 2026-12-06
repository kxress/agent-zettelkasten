## REMOVED Requirements

### Requirement: Project archive selection
**Reason**: Projects are folders in the one archive; `--user` has nothing left to select.
**Migration**: Map the repository to a project folder with `zettel file <project>`.

### Requirement: Project commits touch only notes
**Reason**: The CLI no longer writes into project repositories.
**Migration**: None.

### Requirement: Propagation to the user archive
**Reason**: There is no second archive.
**Migration**: Move notes left in a `<repository>/zettelkasten/` folder into `<project>/zettels/` by following the vault migration document.

### Requirement: Explicit timestamps
**Reason**: Only migration used `--at` and `--no-sync`, and migration now writes files directly.
**Migration**: Write the note file under its UTC ID, then run `zettel sync`.
