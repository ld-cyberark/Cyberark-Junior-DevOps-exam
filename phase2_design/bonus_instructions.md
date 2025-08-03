# Phase 2 Bonus: Log Error Context Enrichment Design

## Objective

Extend the log archiving task by analyzing the log contents for errors and enriching the error context using an external public API (e.g., Wikipedia API).

## After completing the log archiving (Phase 2 main task), you will:

1. **Parse all `.log` files in the `logs/` directory to extract lines containing the keyword `ERROR`.**

2. **Identify distinct error messages** among these extracted lines (e.g., by exact text or relevant error codes).

3. **Design a plan to call a public API** (such as Wikipedia API) to retrieve additional information or context about these errors.

4. **Document your design** in a file named `phase2_bonus_design.txt`.

---

## What to include in your design document (`phase2_bonus_design.txt`):

### 1. Parsing and Classification Approach

- How you will read and parse the log files to extract `ERROR` lines.
- Your method for identifying and grouping distinct error messages.
- Any assumptions or patterns you consider (e.g., error code formats, message similarity).

### 2. API Call Details

- Which public API you plan to use (e.g., Wikipedia API endpoints).
- How you will formulate API requests based on the error messages.
- Handling API responses and potential rate limits or errors.

### 3. Output / Report Format and Location

- What output format you will produce (e.g., a JSON file, enriched log summary, or text report).
- Where this enriched output will be stored (e.g., inside `backup_logs/` or a new directory).
- How you envision presenting the original error alongside the fetched context.

---

## Additional Notes

- **This is a design and planning task; implementation is optional.**  
- You may include **pseudo-code or stub code** illustrating your approach.  
- Focus on clarity, feasibility, and how your design improves log analysis.

---

Good luck!
