# migration Specification

## Purpose

How a v1 request journal is converted into v2 notes.

## Requirements

### Requirement: v1 migration skill
The plugin SHALL ship a `zettel-migrate` skill that the model does not invoke on its own. It SHALL convert every v1 entry into a project archive note with its original time, remove the v1 pack, and report the counts before and after.

#### Scenario: Counts match
- **WHEN** the skill finishes in a repository with a v1 journal
- **THEN** the number of v1 entries equals the number of new notes, and no v1 rules, hooks, tasks or templates remain
