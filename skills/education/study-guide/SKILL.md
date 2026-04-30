---
name: study-guide
description: Create study guides that organize material for retrieval and recall — concept maps, summaries, flashcards, and practice questions.
version: 1.0.0
author: Gnostor Community
license: MIT
metadata:
  hermes:
    tags: [education, study, learning, exam-prep, flashcards, retrieval-practice, students]
---

# Study Guide

Build study materials that work for actual learning — not just pretty notes. Designed around retrieval practice, spaced repetition, and concept connection.

## When to Use

- "Make a study guide for [topic / exam]"
- "Turn these notes into flashcards"
- "Create practice questions on [chapter / unit]"
- "Build a concept map for [subject]"
- "Summarize this textbook chapter for an exam"

## What to Give Me

- **Source material**: notes, textbook chapter, lecture transcript, syllabus
- **Subject and level**: high school, undergrad, grad, professional certification
- **Exam type**: multiple choice, short answer, essay, oral, practical, board exam
- **Time available**: cramming tonight vs. semester-long preparation
- **Known weak spots**: topics you struggle with

## Study Guide Components

A complete study guide has multiple formats because retrieval is strongest when you encounter material multiple ways.

### 1. Topic Map (See the Forest)

```markdown
## [Subject / Unit]

- **Main concept 1**
  - Subconcept A → connects to [Main concept 3]
  - Subconcept B
- **Main concept 2**
  - ...
- **Main concept 3**
  - ...

Key relationships:
- A causes B
- C is the exception to D
- E and F look similar but differ in [...]
```

### 2. Concise Summary (Walk the Trees)

```markdown
## [Topic]

**One-sentence summary:** [The core idea]

**Why it matters:** [Where this connects, what it explains]

**Key terms:** [Definitions in your own words]

**Common pitfalls:** [What students typically get wrong]
```

### 3. Flashcard Deck (Active Recall)

```markdown
Q: [Direct question]
A: [Concise answer]

Q: [Cloze deletion: "The mitochondria is the ___ of the cell"]
A: powerhouse

Q: [Application: "If X happens, what does Y do?"]
A: [Reasoned answer]
```

Mix card types:
- **Definition cards** — term → meaning
- **Concept cards** — meaning → term
- **Application cards** — scenario → which concept applies
- **Comparison cards** — what differentiates A from B
- **Why cards** — fact → reason

### 4. Practice Questions (Test Yourself)

```markdown
**Easy** (recall):
1. [Direct question]
2. [...]

**Medium** (understanding):
1. [Question requiring explanation]
2. [...]

**Hard** (application / analysis):
1. [Scenario or problem]
2. [...]

**Answers with reasoning:** [Not just the answer — why]
```

### 5. Quick-Reference Cheat Sheet

For formulas, frameworks, or commonly confused items, build a one-page reference:
- Formulas with variables defined
- Step-by-step procedures
- Comparison tables (A vs. B vs. C)
- Common exceptions and edge cases

## Study Strategy Principles

- **Active recall beats rereading** — testing yourself, even on what you know, is the strongest study method
- **Spaced repetition** — review at increasing intervals (1 day, 3 days, 1 week, 2 weeks)
- **Interleaving** — mix topics rather than blocking one subject for hours
- **Elaboration** — explain *why* an answer is right, not just *that* it is
- **Concrete examples** — abstract concepts stick when tied to specific instances
- **Self-explanation** — pause and ask "why does this work?" before moving on

## Adapt to Exam Format

- **Multiple choice**: focus on distinguishing similar concepts and trap-spotting
- **Short answer / essay**: practice articulating reasoning, not just facts
- **Board / certification exams**: high-yield first; don't optimize for low-frequency topics
- **Oral exams / vivas**: practice speaking the answers aloud
- **Practicals / labs**: physical procedure rehearsal beats reading about procedure

## Anti-Patterns to Avoid

- Highlighting and rereading (low-yield, feels productive)
- Beautifully formatted notes you never come back to
- Cramming material you don't understand — confused → memorized → forgotten
- Studying everything equally — front-load weak spots and high-weight topics
