# DOM Form Field & Attribute Inspection Reference

## Reliable ATS Field Matching Priority
When mapping verified `candidate_profiles` fields onto unknown employer ATS forms, inspect attributes in this order:
1. `autocomplete` (`given-name`, `family-name`, `email`, `tel`, `country-name`)
2. Associated `<label for="...">` text or enclosing `<label>` text
3. `aria-label` and `aria-labelledby`
4. `name`, `id`, and `placeholder` attributes
5. `data-testid` / `data-qa` attributes used by Greenhouse, Lever, Ashby, Workday, and Personio

## Multi-Step Form Caveats
- Many ATS forms keep Step 2 / Step 3 legal declarations, GDPR consents, and EEO/work-authorization checkboxes inside `.hidden` or `display:none` containers until Step 1 completes.
- Always scan `document.body.textContent` AND `querySelectorAll('input, select, textarea')` across the full DOM so hidden legal checkboxes are caught before submission.
- Verify `input[type="file"]` `accept` attributes match generated `.pdf` / `.docx` artifacts before staging uploads.
