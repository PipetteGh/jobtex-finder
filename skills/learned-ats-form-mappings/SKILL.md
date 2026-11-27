---
name: learned-ats-form-mappings
description: Self-learned per-domain ATS form selectors, apply-button patterns, file upload triggers, and validation blockers continuously improved by Jobtex Browser Automation Worker.
license: MIT
metadata:
  author: jobtex-self-learning
  version: "1.0.0"
  category: self-learned
---

# Self-Learned ATS Form Mappings

Updated automatically from live Playwright form executions (40 domains learned).

## jobs.ashbyhq.com
- Attempts: 980 | Confirmed submissions: 107 | Updated: 2026-11-27T10:58:27.748Z
- Apply entry triggers: Powered by Ashby, Application
- Learned DOM click sequence: `button:has-text("Submit Application")`
- Learned submit selector: `button:has-text("Submit Application")`
- Learned field mappings: `full_name` <= `input#_systemfield_name` ("Name"); `email` <= `input#_systemfield_email` ("Email"); `cover_letter` <= `textarea#additionalInformation` ("Additional information"); `email` <= `input#\39 2b8fe1a-ec21-477d-927c-869d7f7fd26d` ("Confirm Email Address"); `willing_to_relocate` <= `textarea#\37 4bd74b8-5fd5-478c-918c-8a3f3380d1cd` ("What location to relocate to (If International)"); `linkedin` <= `input#\39 979ab88-9258-4583-bd22-bcd4b8cd6e6a` ("LinkedIn Profile"); `willing_to_relocate` <= `textarea#\35 8cfd5eb-8984-47bb-933f-7a0a05236393` ("Are you either living in/ close to Berlin or are you willing"); `linkedin` <= `input#ab4fc714-5c54-42c3-afef-f8899dad9f99` ("LinkedIn Profile"); `cover_letter` <= `textarea#b82d23de-2f68-4bc3-a7ea-e507547382eb` ("Is there any additional information you'd like to add?"); `linkedin` <= `input#\34 34d8ffe-3ccb-429c-ade2-6d9a385a146b` ("LinkedIn")
- Auto-learned failure fixes: "namemissing entry for required field: phone numbermissing e" => `phone` (4x); "phone number" => `phone` (1x); "what is your current salary?" => `salary_numeric` (1x); "what are your salary expectations?" => `salary_numeric` (1x)
- Known blockers/gates: Missing required field: Resume; CAPTCHA/anti-bot challenge detected; Your form needs correctionsMissing entry for required field: Where are you currently based?; Missing required field: Tell us a little about why you are interested in this role!; Missing required field: What is the earliest date you can join us?

## job-boards.greenhouse.io
- Attempts: 712 | Confirmed submissions: 30 | Updated: 2026-11-27T10:59:07.991Z
- Learned field mappings: `city` <= `input#candidate-location` ("Location (City)*"); `country` <= `input#country` ("Country*"); `first_name` <= `input#preferred_name` ("Preferred First Name"); `country` <= `input#question_9273449005` ("Country*"); `visa_sponsorship` <= `input#question_32540647003` ("Will you now or in the future require sponsorship for employ"); `first_name` <= `input#first_name` ("First Name*"); `last_name` <= `input#last_name` ("Last Name*"); `visa_sponsorship` <= `input#question_32540646003` ("Are you legally authorized to work in the United Kingdom for"); `full_name` <= `input#question_63427620` ("Legal Name (if different than above)"); `linkedin` <= `input#question_63427621` ("Would you like to include your LinkedIn profile, personal we")
- Auto-learned failure fixes: "how did you hear about us?" => `source_channel` (23x); "school" => `education_school` (16x); "how did you hear about fanatics?" => `source_channel` (15x); "degree" => `education_degree` (14x); "i hereby freely give my prospective employer consent to use" => `affirmative_policy` (12x); "gdpr consent" => `affirmative_policy` (10x); "how would you describe your gender?" => `eeo_decline` (8x); "race" => `eeo_decline` (8x)
- Known blockers/gates: Missing required field: Location (City)*; Missing required field: Are you comfortable to undertake a minimum of 30-40 outbound; Missing required field: This position is based in Sweden. Are you located in this lo; Missing required field: First Name*; Missing required field: Last Name*

## jobs.lever.co
- Attempts: 132 | Confirmed submissions: 0 | Updated: 2026-11-27T10:02:35.912Z
- Learned field mappings: `portfolio` <= `input[name="urls[Portfolio]"]` ("Portfolio URL"); `current_employer` <= `input[name="org"]` ("Current company")
- Auto-learned failure fixes: "location" => `location_city` (1x)
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Post-submit interactive CAPTCHA/anti-bot challenge detected; File exceeds the maximum upload size of 100MB. Please try a smaller size.; Post-repair interactive CAPTCHA/anti-bot challenge detected

## job-boards.eu.greenhouse.io
- Attempts: 81 | Confirmed submissions: 4 | Updated: 2026-11-27T10:46:33.960Z
- Learned field mappings: `language_question` <= `input#question_9664390101` ("What level of German can you communicate at (written and spo"); `country` <= `input#question_9664391101` ("Do you reside in the country where this role is listed? *"); `country` <= `input#question_9664392101` ("Are you authorized to work in the country you're applying fo"); `source` <= `input#question_7338108101` ("How did you find out about this job opportunity?*"); `country` <= `input#question_9534141101` ("Country / Place of Residence*"); `country` <= `input#question_9534159101` ("Country / Place of Residence*"); `source` <= `input#question_7338165101` ("How did you find out about this job opportunity?*"); `city` <= `input#candidate-location` ("Location (City)*"); `language_question` <= `input#question_8437458101` ("What is your English language skill level?*"); `visa_sponsorship` <= `input#question_9664394101` ("What is your current type of work permit?")
- Auto-learned failure fixes: "country / place of residence" => `location_city` (18x); "how did you hear about cato networks? (multiple choice)" => `source_channel` (6x); "school" => `education_school` (4x); "degree" => `education_degree` (4x); "discipline" => `education_discipline` (4x); "how did you hear about this opening?" => `source_channel` (4x); "contact preferences: phone" => `phone` (4x); "do you require relocation support to join us in norway?" => `location_city` (4x)
- Known blockers/gates: Missing required field: This role involves regular global travel and spending extend; Missing required field: What are your base salary expectations for this role?*; CAPTCHA/anti-bot challenge detected; Missing required field: GitHub profile*; Missing required field: GDPR information*

## apply.workable.com
- Attempts: 46 | Confirmed submissions: 7 | Updated: 2026-11-27T09:57:10.162Z
- Apply entry triggers: Application, Bewerbung, workable:/apply/, HelpSVGs not supported by this browser.
- Learned field mappings: `country` <= `input#country` ("country"); `city` <= `input#city` ("city"); `headline` <= `input#headline` ("Headline (Optional)"); `notice_period` <= `input#CA_43664` ("*What is your current notice period or availability to start"); `notice_period` <= `input#QA_12765539` ("*What is your notice period?"); `notice_period` <= `textarea#CA_12152` ("*Notice Period"); `current_title` <= `input#headline` ("Headline (Optional)"); `notice_period` <= `input#QA_12882486` ("*What is your notice period?"); `years_experience_question` <= `input#QA_12817846` ("*How many years of experience do you have in information sec")
- Known blockers/gates: Missing required field: SVGs not supported by this browser.; Missing required field: CA_19722; Missing required field: CA_33475

## www.arbeitnow.com
- Attempts: 34 | Confirmed submissions: 31 | Updated: 2026-11-27T10:46:12.879Z
- Apply entry triggers: Apply Now, arbeitnow:/apply
- Learned field mappings: `email` <= `input[name="emailAddress"]` ("Enter your email"); `last_name` <= `input#last_name` ("Last name")

## career.quantum-systems.com
- Attempts: 29 | Confirmed submissions: 1 | Updated: 2026-11-27T09:58:15.488Z
- Learned field mappings: `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7798702\.content-radix-\:R22qnl9r6l\:` ("Earliest possible start date *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7795648\.content-radix-\:R22qnl9r6l\:` ("Earliest possible start date *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7406489\.content-radix-\:R22qnl9r6l\:` ("Earliest possible start date *")
- Auto-learned failure fixes: "desired annual salary incl. all allowances" => `salary_numeric` (7x); "earliest possible start date" => `date_or_immediate` (5x); "please name all citizenships you have" => `citizenship` (5x)
- Known blockers/gates: Invalid file type; Missing required field: Full name *; Missing required field: Email address *; Missing required field: Photo; Missing required field: CV or resume *

## jobs.eu.lever.co
- Attempts: 26 | Confirmed submissions: 0 | Updated: 2026-11-27T10:52:31.172Z
- Learned field mappings: `current_employer` <= `input[name="org"]` ("Current company")
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Post-submit interactive CAPTCHA/anti-bot challenge detected; File exceeds the maximum upload size of 100MB. Please try a smaller size.; Post-repair interactive CAPTCHA/anti-bot challenge detected

## tytantechnologiesgmbh.recruitee.com
- Attempts: 21 | Confirmed submissions: 0 | Updated: 2026-11-27T10:09:21.518Z
- Learned field mappings: `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7735422\.content-radix-\:R26qnl9r6l\:` ("What is your earliest possible start date? *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7735371\.content-radix-\:R26qnl9r6l\:` ("What is your earliest possible start date? *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7797922\.content-radix-\:R26qnl9r6l\:` ("What is your earliest possible start date? *"); `citizenship` <= `input#input-candidate\.openQuestionAnswers\.7735426\.content-radix-\:R2eqnl9r6l\:` ("What is your nationality? *"); `visa_sponsorship` <= `input#input-candidate\.openQuestionAnswers\.7735373\.content-radix-\:R2aqnl9r6l\:` ("What type of work permit do you have to work in Germany? *"); `citizenship` <= `input#input-candidate\.openQuestionAnswers\.7735375\.content-radix-\:R2eqnl9r6l\:` ("What is your nationality? *"); `visa_sponsorship` <= `input#input-candidate\.openQuestionAnswers\.7797924\.content-radix-\:R2aqnl9r6l\:` ("What type of work permit do you have to work in Germany? *"); `citizenship` <= `input#input-candidate\.openQuestionAnswers\.7797926\.content-radix-\:R2eqnl9r6l\:` ("What is your nationality? *")
- Auto-learned failure fixes: "what is your salary expectation?" => `salary_numeric` (8x); "what is your earliest possible start date?" => `date_or_immediate` (8x); "what is your nationality?" => `citizenship` (8x)
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Request Blocked You have been blocked. If you believe this in error, please go to support.indeed.com and reference the f; Missing required field: Full name *; Missing required field: Email address *; Missing required field: What makes you a strong fit for this position? (Max 3 senten

## www.epicgames.com
- Attempts: 17 | Confirmed submissions: 0 | Updated: 2026-11-27T08:49:09.171Z
- Apply entry triggers: Apply for this position
- Learned field mappings: `country` <= `input#phoneCountry` ("Country⁠*⁠:"); `source` <= `input#react-select-4-input` ("How did you hear about this job posting?⁠*⁠:"); `visa_sponsorship` <= `input#react-select-5-input` ("Do you now, or will you in the future, require sponsorship f"); `school` <= `input#react-select-8-input` ("School⁠⁠⁠⁠:"); `degree` <= `input#react-select-9-input` ("Degree⁠⁠⁠⁠:"); `discipline` <= `input#react-select-10-input` ("Discipline⁠⁠⁠⁠:"); `phone` <= `input#questions\.phone` ("Phone⁠*⁠:"); `affirmative_policy` <= `input#react-select-6-input` ("I acknowledge that I have read and understand the Epic Games"); `affirmative_policy` <= `input#react-select-7-input` ("I confirm all answers provided by me within this application")
- Auto-learned failure fixes: "educations[0].end_date.year" => `education_year` (1x)
- Known blockers/gates: Missing required field: educations[0].start_date.year; Missing required field: educations[0].end_date.year

## deintraumjobwartet.recruitee.com
- Attempts: 15 | Confirmed submissions: 0 | Updated: 2026-11-27T09:54:38.202Z
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Missing required field: Vor- und Nachname *; Missing required field: E-Mail-Adresse *; Dieses Feld ist erforderlich und darf nicht leer gelassen werden.; Missing required field: Telefonnummer *

## www.karriere.at
- Attempts: 14 | Confirmed submissions: 0 | Updated: 2026-11-27T06:42:43.319Z
- Apply entry triggers: Jetzt bewerben, smart bewerben, apply-link, financejobs.at
- Known blockers/gates: CAPTCHA/anti-bot challenge detected

## careers.bunq.com
- Attempts: 14 | Confirmed submissions: 0 | Updated: 2026-11-27T10:59:10.517Z
- Apply entry triggers: Apply now
- Learned field mappings: `language_question` <= `select#input-q_4483582-r3d` ("How do you assess your writing and speaking English skills?*"); `language_question` <= `select#input-q_4483703-r45` ("How would you rate your practical proficiency with building "); `language_question` <= `select#input-q_4483594-r48` ("Please indicate your proficiency in Dutch (speaking, reading"); `language_question` <= `select#input-q_4483582-r2e` ("How do you assess your writing and speaking English skills?*"); `language_question` <= `select#input-q_4483703-r36` ("How would you rate your practical proficiency with building "); `language_question` <= `select#input-q_4483594-r39` ("Please indicate your proficiency in Dutch (speaking, reading"); `language_question` <= `select#input-q_4483582-r2m` ("How do you assess your writing and speaking English skills?*"); `language_question` <= `select#input-q_4483703-r3e` ("How would you rate your practical proficiency with building "); `language_question` <= `select#input-q_4483594-r3h` ("Please indicate your proficiency in Dutch (speaking, reading"); `language_question` <= `select#input-q_4483582-r20` ("How do you assess your writing and speaking English skills?*")
- Known blockers/gates: This field is required; Missing required field: Which visa situation fits you best?*; Missing required field: How do you assess your writing and speaking English skills?*; Missing required field: Do you agree and confirm with the above mentioned terms (con; Missing required field: How do you usually approach your work, its impact, and solvi

## baeckergoertz.recruitee.com
- Attempts: 13 | Confirmed submissions: 0 | Updated: 2026-11-27T09:55:46.464Z
- Auto-learned failure fixes: "bitte geben sie uns ihre gehaltvorstellung an?" => `salary_numeric` (5x)
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Dieses Feld ist erforderlich und darf nicht leer gelassen werden.; Missing required field: Bitte laden Sie hier Ihre Zeugnisse / Arbeitsproben hoch *; Post-repair interactive CAPTCHA/anti-bot challenge detected

## gridscale.recruitee.com
- Attempts: 12 | Confirmed submissions: 1 | Updated: 2026-11-27T09:50:37.803Z
- Auto-learned failure fixes: "what is the earliest date you would be available to start?" => `date_or_immediate` (3x); "what are your salary expectations?" => `salary_numeric` (3x)
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Post-repair interactive CAPTCHA/anti-bot challenge detected

## www.arbeitnow.ch
- Attempts: 12 | Confirmed submissions: 12 | Updated: 2026-11-27T10:46:40.438Z
- Apply entry triggers: Apply Now, arbeitnow:/apply
- Learned field mappings: `email` <= `input[name="emailAddress"]` ("Enter your email")

## globalsurvivorsfund1.recruitee.com
- Attempts: 11 | Confirmed submissions: 0 | Updated: 2026-11-27T08:40:10.092Z
- Learned field mappings: `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7801366\.content-radix-\:R16qnl9r6l\:` ("What is your earliest start date *"); `cover_letter` <= `textarea#input-candidate\.openQuestionAnswers\.7801367\.content-radix-\:R18qnl9r6l\:` ("Additional information (optional)")
- Auto-learned failure fixes: "what is your earliest start date" => `date_or_immediate` (3x)
- Known blockers/gates: This field is required and can not be left empty.; Missing required field: What is your earliest start date *; Network error.; Missing required field: Cover letter *; Missing required field: Full name *

## jobs.trustflight.io
- Attempts: 9 | Confirmed submissions: 0 | Updated: 2026-11-27T09:57:34.270Z
- Known blockers/gates: Request Blocked You have been blocked. If you believe this in error, please go to support.indeed.com and reference the f; CAPTCHA/anti-bot challenge detected; Post-repair interactive CAPTCHA/anti-bot challenge detected

## cigusgmbh.recruitee.com
- Attempts: 9 | Confirmed submissions: 0 | Updated: 2026-11-27T09:56:54.949Z
- Auto-learned failure fixes: "candidate.agreements.1.consent" => `affirmative_policy` (10x); "candidate.agreements.2.consent" => `affirmative_policy` (10x)
- Known blockers/gates: Dieses Feld ist erforderlich und darf nicht leer gelassen werden.; Missing required field: Allgemeine Anrede *; Missing required field: candidate.agreements.1.consent; Missing required field: candidate.agreements.2.consent

## www.teneo.com
- Attempts: 8 | Confirmed submissions: 0 | Updated: 2026-11-27T09:48:14.919Z

## clockworkpeople.se
- Attempts: 7 | Confirmed submissions: 0 | Updated: 2026-11-27T08:38:43.770Z
- Learned field mappings: `phone` <= `input#people_phone` ("Telefon"); `phone` <= `input#interest_phone` ("Telefon"); `first_name` <= `input#interest_firstname` ("Förnamn*"); `last_name` <= `input#interest_lastname` ("Efternamn*"); `email` <= `input#interest_email` ("Email*"); `first_name` <= `input#people_firstname` ("Förnamn*"); `last_name` <= `input#people_lastname` ("Efternamn*")
- Known blockers/gates: No employer application form detected; Missing required field: Jag har tagit del av vår integritetspolicy *; Missing required field: Jag har tagit del av vår integritetspolicy

## fortius.recruitee.com
- Attempts: 7 | Confirmed submissions: 0 | Updated: 2026-11-27T08:44:16.626Z
- Known blockers/gates: Request Blocked You have been blocked. If you believe this in error, please go to support.indeed.com and reference the f; CAPTCHA/anti-bot challenge detected; Missing required field: Full name *; Missing required field: Email address *; Post-repair interactive CAPTCHA/anti-bot challenge detected

## jobs.polytalent.de
- Attempts: 7 | Confirmed submissions: 1 | Updated: 2026-11-27T09:44:21.723Z
- Learned DOM click sequence: `button#radix-\:r6\:-trigger-offer-application-form`
- Known blockers/gates: Missing required field: Vor- und Nachname *; Missing required field: E-Mail-Adresse *; CAPTCHA/anti-bot challenge detected; Missing required field: Lebenslauf *

## epilot.recruitee.com
- Attempts: 7 | Confirmed submissions: 1 | Updated: 2026-11-27T09:53:08.911Z
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Post-repair interactive CAPTCHA/anti-bot challenge detected; Something went wrong.

## companiongroupltd.recruitee.com
- Attempts: 7 | Confirmed submissions: 1 | Updated: 2026-11-27T09:49:37.878Z
- Learned field mappings: `language_question` <= `textarea#input-candidate\.openQuestionAnswers\.7800439\.content-radix-\:R1cqnl9r6l\:` ("What is your level of English? *")
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Post-submit interactive CAPTCHA/anti-bot challenge detected

## js.stripe.com
- Attempts: 7 | Confirmed submissions: 0 | Updated: 2026-11-27T10:29:43.359Z
- Known blockers/gates: Email OTP verification code required; Post-OTP confirmation text not detected

## jobb.thalamusit.se
- Attempts: 6 | Confirmed submissions: 2 | Updated: 2026-11-26T15:11:50.632Z
- Known blockers/gates: Telefon är ogiltig; Text måste anges; Boolean måste anges; Missing required field: När kan du starta?*Obligatoriskt; Missing required field: Kan du tänka dig arbeta skift?*Obligatoriskt

## go-e.com
- Attempts: 6 | Confirmed submissions: 0 | Updated: 2026-11-27T09:48:50.843Z
- Learned field mappings: `linkedin` <= `input#greenhouse-3587-linkedin` ("LinkedIn")
- Known blockers/gates: Missing required field: CV (max. 5 MB) *; Missing required field: E-Mail; Missing required field: FieldsElement--privacyText-checkbox

## jobsinenglish.dk
- Attempts: 6 | Confirmed submissions: 0 | Updated: 2026-11-27T10:28:40.430Z
- Known blockers/gates: No employer application form detected

## careers.qbemanning.se
- Attempts: 5 | Confirmed submissions: 0 | Updated: 2026-11-27T08:39:07.462Z
- Learned field mappings: `city` <= `input#candidate_answers_attributes_1_text` ("Ange din bostadsadress (gata, postnummer och ort).*Obligator"); `notice_period` <= `input#candidate_answers_attributes_2_text` ("Från och med när är du tillgänglig? (Ange även eventuell upp")
- Known blockers/gates: Date måste anges; Text måste anges; Boolean måste anges; Telefon är ogiltig; Adress måste anges

## career.forefrontamplify.se
- Attempts: 5 | Confirmed submissions: 1 | Updated: 2026-11-26T15:42:31.588Z
- Known blockers/gates: Text måste anges; måste anges; Telefon är ogiltig; Missing required field: Vilket av Sveaskogs kontor arbetar du helst från?*Obligatori

## career.alfalaval.com
- Attempts: 5 | Confirmed submissions: 0 | Updated: 2026-11-26T19:43:12.400Z
- Learned field mappings: `first_name` <= `input#form_first_name_2_0_0` ("First Name (required) f1f6e0d6"); `last_name` <= `input#form_last_name_2_0_1` ("Last Name (required) 42ad9e6b"); `email` <= `input#form_email_2_0_2` ("Email (required) 4d554986"); `email` <= `input#form_referral_email_2_0_3` ("Email"); `first_name` <= `input#form_first_name_4_1_0` ("First Name (required) 156b5946"); `last_name` <= `input#form_last_name_4_1_1` ("Last Name (required) 5a02f8ae"); `email` <= `input#form_email_4_1_2` ("Email (required) df3d4b44")
- Known blockers/gates: Kiosk mode; Missing required field: First Name (required) f1f6e0d6; Missing required field: Last Name (required) 42ad9e6b; Missing required field: Email (required) 4d554986; Email OTP verification code required

## careers.northwave-cybersecurity.com
- Attempts: 5 | Confirmed submissions: 0 | Updated: 2026-11-27T09:55:09.001Z
- Known blockers/gates: Missing required field: Full name *; Missing required field: Email address *; Request Blocked You have been blocked. If you believe this in error, please go to support.indeed.com and reference the f; Post-repair interactive CAPTCHA/anti-bot challenge detected

## karriere.evolve-digital.de
- Attempts: 5 | Confirmed submissions: 0 | Updated: 2026-11-27T09:49:36.493Z
- Auto-learned failure fixes: "gehaltsvorstellung: welches brutto-monatsgehalt stellst du d" => `salary_numeric` (1x)
- Known blockers/gates: Dieses Feld ist erforderlich und darf nicht leer gelassen werden.; Missing required field: Foto *; Missing required field: Lebenslauf *

## rebuy.recruitee.com
- Attempts: 4 | Confirmed submissions: 1 | Updated: 2026-11-27T08:48:53.459Z
- Learned field mappings: `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7795104\.content-radix-\:R28qnl9r6l\:` ("What is your notice period? When can you start working with "); `years_experience_question` <= `textarea#input-candidate\.openQuestionAnswers\.7795107\.content-radix-\:R2eqnl9r6l\:` ("How many years have you worked in management consulting and "); `language_question` <= `input#input-candidate\.openQuestionAnswers\.7795108\.content-radix-\:R2gqnl9r6l\:` ("What is your level of German? *")
- Auto-learned failure fixes: "what salary range are you looking into for this role?" => `salary_numeric` (1x)
- Known blockers/gates: Missing required field: Full name *; Missing required field: Email address *; Missing required field: Current Physical Address *; Missing required field: Yes; Missing required field: No

## quicke.teamtailor.com
- Attempts: 4 | Confirmed submissions: 1 | Updated: 2026-11-26T15:11:42.259Z
- Known blockers/gates: Boolean can't be blank; Phone is invalid

## jobs.spar.at
- Attempts: 4 | Confirmed submissions: 0 | Updated: 2026-11-26T19:48:57.337Z
- Known blockers/gates: Dieses Feld ist erforderlich; (!)Dieses Feld ist erforderlich; Missing required field: Benutzername; Missing required field: Passwort; (!) Der Benutzername ist erforderlich.

## web106.reachmee.com
- Attempts: 4 | Confirmed submissions: 0 | Updated: 2026-11-26T20:12:20.749Z
- Apply entry triggers: Ansök
- Learned field mappings: `country` <= `select#prof_countrycode` ("Land*")
- Known blockers/gates: E-post är obligatoriskt; Fyll i ett giltigt postnummer (endast siffror är tillåtna); Missing required field: E-postadress*; Missing required field: Postnummer*; Missing required field: prof_cvtext

## cbsconsulting.recruitee.com
- Attempts: 4 | Confirmed submissions: 0 | Updated: 2026-11-27T08:50:59.898Z
- Known blockers/gates: Missing required field: Vor- und Nachname *; Missing required field: E-Mail-Adresse *; Missing required field: candidate.openQuestionAnswers.6184794.flag; Dieses Feld ist erforderlich und darf nicht leer gelassen werden.; Missing required field: Allgemeine Anrede *

## www.fanduel.careers
- Attempts: 4 | Confirmed submissions: 0 | Updated: 2026-11-26T21:05:45.057Z
- Known blockers/gates: CAPTCHA/anti-bot challenge detected
