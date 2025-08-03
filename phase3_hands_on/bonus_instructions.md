# Phase 3 BONUS: Log Error API Integration Implementation

Extend your Phase 2 backup script and Docker container with the following:

1. Parse all `.log` files in the `logs/` directory inside the container.
2. Extract all distinct ERROR messages (lines containing "ERROR:").
3. For each distinct error:
    - Count its occurrences.
    - Query a public API (e.g., Wikipedia API at `https://en.wikipedia.org/api/rest_v1/page/summary/{error_term}`) to fetch a short explanation or summary of the error.
4. Generate a Markdown report `error_context_report.md` inside the `backup_logs/` directory that includes:
    - Each error message
    - Number of occurrences
    - The summary text from the API or a note if no summary was found.
5. Your Docker container must produce this report when run, assuming logs are mounted or copied inside.

---
