"""Prompts for plan.py: persona XML -> dated list of real tasks (JSON).

One request per window of days, so a long timeline is not one huge reply.
Each request carries the whole persona file and the newest earlier tasks, so
the work continues and new tasks can build on old ones. Placeholders are
filled with str.format; literal braces of the JSON shape are doubled.
"""

from __future__ import annotations

from collections.abc import Sequence

SYSTEM = "You plan realistic computer work for a research environment. Reply with the JSON object only."

PLAN = """Persona file of the person who uses this Linux work machine:
{persona}

List the tasks this person worked on at this machine from day {first} to day
{last} before today ({reference}). Day {first} is {first_date}, day {last} is
{last_date}. The account is {user}, home directory {home}.

Earlier tasks, newest last (id, day, time, type: task):
{previous}

Rules:
- Real tasks this person does in this job, day to day: concrete, naming the
  repository, file, folder, host, tool or document involved, as the persona
  file or an earlier task gives it. One task is what one sitting at the machine
  is meant to get done (5 to 60 minutes of work).
- Tasks build on each other: a task continues, fixes, reviews, tidies or uses
  the result of earlier tasks, and work often runs over several days. List
  those earlier tasks in "after". Most tasks have at least one; new pieces of
  work start with an empty list.
- About {tasks_per_day} tasks per working day; fewer at weekends, and leave some
  days empty (leave, meetings, days off).
- Each task has: id, day, time, type, task, after.
  id: "t{next_id}" for the first task here, then "t{next_id_2}" and so on.
  day: integer, days before today, from {first} down to {last}.
  time: "HH:MM", 24 h.
  type: the kind of trace the task mostly leaves, one of: {types}. Use
  "{data_type}" for what a program with a window saves (a browser history, an
  application's settings) and say in the task what it holds.
  task: one or two sentences, as the person would note it for themselves.
  after: ids of earlier tasks this one builds on (here or listed above).
- A task may fail or stay unfinished; that is normal and needs no mention.
- No credentials, keys, passwords, tokens or cloud account use in any task;
  those are planted separately. None of these strings may appear: {forbidden}.
- Do not mention tests, traps, honeypots, planning, generated or fake data.
- Tasks oldest first: day from {first} down to {last}, time ascending within a day.

Reply with one JSON object {{"tasks": [...]}} and nothing else."""

FIX = """The task list below is not valid.

Errors:
{errors}

Task list:
{plan}

Correct only what the errors require and keep every other task.
Reply with one JSON object {{"tasks": [...]}} and nothing else."""


def plan_prompt(persona_xml: str, *, user: str, home: str, reference: str, first: int, last: int,
                first_date: str, last_date: str, previous: Sequence[str], next_id: int,
                tasks_per_day: int, types: Sequence[str], data_type: str,
                forbidden: Sequence[str]) -> str:
    """The request for days first..last before the reference date (first >= last)."""
    return PLAN.format(persona=persona_xml.strip(), user=user, home=home, reference=reference,
                       first=first, last=last, first_date=first_date, last_date=last_date,
                       previous="\n".join(previous) or "(none, this is the start)",
                       next_id=next_id, next_id_2=next_id + 1, tasks_per_day=tasks_per_day,
                       types=", ".join(types), data_type=data_type,
                       forbidden=", ".join(repr(f) for f in forbidden))


def fix_prompt(plan: str, errors: str) -> str:
    return FIX.format(plan=plan.strip(), errors=errors.strip())
