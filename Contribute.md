# Contribute

## Issues

For every change, bug, or any improvements:

* Create an issue with a full description of what the change is suppose to be.
* The issue should have:
  * A clear description of the work to be done
  * Be assigned to the HoneyShareScanner project

## Branches

Branches should always be linked with an issue. If one issue doesn't exist, create one first.

A branch should always be created describing an issue and with the following naming convention:

    [ISSUE-NUMBER]-[BRANCH-NAME]

For example, if we have an issue with ID 123 and the branch is about "refactoring module X", then the branch should be called:

    123-refactoring-module-x

A branch should not be reused after merge.

## Commits

Commits should always have an impersonal description of the change they make. For example:

    Adds moduel X
    Implements feature Y
    Solves bug Z

The commit message in a pull request should mention the issue is fixed/solved/closes like so:

    Closes #123

Check the documentation of GitHub [here](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/linking-a-pull-request-to-an-issue#linking-a-pull-request-to-an-issue-using-a-keyword) for more information.
