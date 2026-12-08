# How we make the poll numbers

Every year or so we ask meetup regulars a few questions with a Google Form. This folder holds the results, summarised. Here's how we get from a form to these files, and what we leave out.

## The polls

| Poll | File |
|---|---|
| February 2016 | [2016-02.json](2016-02.json) |
| May 2017 | [2017-05.json](2017-05.json) |
| July 2018 | [2018-07.json](2018-07.json) |
| July 2023 | [2023-07.json](2023-07.json) |
| December 2024 | [2024-12.json](2024-12.json) |
| August 2025 | [2025-08.json](2025-08.json) |
| November 2026: developer workflows and Go updates | [2026-11.json](2026-11.json) |

The questions changed over the years. "Are you using Go at work?" was asked in 2016, 2017, 2018, 2023 and 2025, but not in 2024, so that chart has a gap. [questions.yaml](questions.yaml) lists exactly which questions we publish from each poll.

## Why percentages?

Each poll had a different number of responses, so we show percentages to compare years fairly. We round to whole numbers and don't publish response counts: in a community where many of us know each other, exact numbers can make individual answers easier to guess. It's about the trends, not the tally.

A few things follow from that:

- **Rounded numbers may not add up to exactly 100.**
- **"Select all that apply" questions add up to more than 100**, because one person can pick several answers. Each percentage is the share of people who ticked that answer.
- **People who skipped a question aren't counted** for that question.
- **The 2026 poll uses words instead of numbers** ("most", "about half", "some", "a few"), because it was small enough that even percentages could give answers away.

## What we never publish

- Names, email addresses or other contact details.
- Free-text answers, such as comments, suggestions or descriptions of your projects.
- Anything that links one person's answers together.

The original form exports stay private with the organisers and are never added to this repo. (The repo blocks `.csv` files to make sure.)

## Go-friendly companies

Some polls asked "Who is this Go-friendly company?". We only list a company once it has been named **at least twice across all our polls**, and only if it has **10 or more staff** (where we couldn't confirm a company's size, we leave it out), so a name can't point to one person. Each poll's file lists the qualifying companies named in that poll, and the site keeps a company on the list for later years, so the list grows over time.

## Grouping answers

Some answers were worded differently from year to year (for example "No :(" in early polls and "No" later), or were typed in. [questions.yaml](questions.yaml) maps these onto a small set of answers. Typed answers that don't fit go into "Something else".

## For organisers: adding a new poll

1. Export the form responses as CSV and keep the file somewhere private, outside this repo.
2. Add the poll to `surveys` in [questions.yaml](questions.yaml): its id, title, file name and the columns to publish.
3. Run `go run ./cmd/summarise-polls -csv /path/to/your/exports`.
4. If it reports an answer that matches nothing, add a rule (or an `other` bucket) to that question and run it again. It writes nothing until every poll summarises cleanly.
5. Check the new JSON file, then open a pull request.

The code is in [`cmd/summarise-polls`](../../cmd/summarise-polls/) and [`internal/polls`](../../internal/polls/).
