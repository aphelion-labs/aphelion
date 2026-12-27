## ADDED Requirements

### Requirement: The caller decides how many results it gets, and partial matches fill the default

Search SHALL return as many results as the call asks for, best first, and SHALL NOT have a maximum (owner decision, issue #3, 2026-12-25). When the call names no number, the answer SHALL hold at most 10 (owner decision, issue #3, 2026-12-25): the nodes that hold all the words of a phrasing first, then partial matches, until it holds 10 or every node that matches (draft ADR 0056).

#### Scenario: Default number

- **WHEN** 14 nodes hold all the words and the call names no number
- **THEN** the answer holds 10 results

#### Scenario: Partial matches fill up

- **WHEN** 2 nodes hold all the words, 30 hold some, and the call names no number
- **THEN** the answer holds 10 results: the 2 first, then the first 8 partial matches

#### Scenario: Fewer matches than the default

- **WHEN** 1 node holds all the words, 3 hold some, and the call names no number
- **THEN** the answer holds the 4

#### Scenario: Partial match of another phrasing

- **WHEN** a call names no number and asks in two phrasings, 3 nodes hold all the words of the first, and node A is the first partial match of the second
- **THEN** the answer holds A after the 3

#### Scenario: Large number

- **WHEN** a call asks for 1,000 results and 1,200 nodes match
- **THEN** the answer holds 1,000 results

## MODIFIED Requirements

### Requirement: An answer says how to get the rest

A search answer SHALL say how many nodes match, how many of them hold all the words, and, when there are more than it holds, from which place to ask for the rest. A call MAY start at any place. A number or a place that is not a whole number of at least 1 SHALL be refused with 400.

#### Scenario: More full matches

- **WHEN** 14 nodes hold all the words and the call names no number
- **THEN** the answer says that 14 nodes match and hold all the words, and that the next ones start at place 11

#### Scenario: More partial matches

- **WHEN** 2 nodes hold all the words, 30 hold some, and the call names no number
- **THEN** the answer says that 32 nodes match, that 2 of them hold all the words, and that the next ones start at place 11

#### Scenario: Next page

- **WHEN** a client asks the same question from place 11 with a count of 10
- **THEN** the answer holds the results at places 11 to 20 of the same order

#### Scenario: Not a number

- **WHEN** a client asks for 0 or for `many` results
- **THEN** the hub answers 400

## REMOVED Requirements

### Requirement: The caller decides how many results it gets

**Reason**: An answer without a count ended after the nodes that hold all the words of a phrasing, so that partial matches did not fill it up. On 330 searches that agents made, this hid the right note in 32 answers, 31 of them in calls with several phrasings, where one phrasing's full matches cut off the others (issue #4, experiment 16, 2026-12-27; draft ADR 0056).

**Migration**: Replaced by the requirement "The caller decides how many results it gets, and partial matches fill the default", which keeps the count, the default of 10 and the missing maximum, and fills the default answer with partial matches after the full ones. A client that read the end of a default answer as the end of the full matches reads `with_all_words` instead.
