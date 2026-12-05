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
- Attempts: 2332 | Confirmed submissions: 520 | Updated: 2026-12-05T04:17:19.398Z
- Apply entry triggers: Powered by Ashby, Application, ashby:/application
- Learned DOM click sequence: `button:has-text("Submit Application")`
- Learned submit selector: `button:has-text("Submit Application")`
- Learned field mappings: `full_name` <= `input#_systemfield_name` ("Name"); `email` <= `input#_systemfield_email` ("Email"); `cover_letter` <= `textarea#additionalInformation` ("Additional information"); `email` <= `input#\39 2b8fe1a-ec21-477d-927c-869d7f7fd26d` ("Confirm Email Address"); `willing_to_relocate` <= `textarea#\37 4bd74b8-5fd5-478c-918c-8a3f3380d1cd` ("What location to relocate to (If International)"); `visa_sponsorship` <= `textarea#f7a6c2d3-6b61-434d-8eaa-552446fd0bdb` ("If you will require VISA sponsorship the UK, please provide "); `linkedin` <= `input#\37 33a1560-36b2-43cf-8280-2b3f88a52010` ("LinkedIn Profile"); `notice_period` <= `input#\34 35675cd-9215-4969-a5f1-76c01ac86b75` ("What is your earliest starting date / what is your notice pe"); `linkedin` <= `input#\39 979ab88-9258-4583-bd22-bcd4b8cd6e6a` ("LinkedIn Profile"); `willing_to_relocate` <= `textarea#\35 8cfd5eb-8984-47bb-933f-7a0a05236393` ("Are you either living in/ close to Berlin or are you willing")
- Auto-learned failure fixes: "where did you hear about this vacancy?" => `source_channel` (108x); "resumemissing entry for required field: current locationmis" => `location_city` (30x); "resumemissing entry for required field: locationmissing ent" => `location_city` (26x); "current job title?" => `current_title` (24x); "locationmissing entry for required field: how did you hear" => `source_channel` (24x); "location" => `location_city` (12x); "resumemissing entry for required field: current job title?m" => `current_title` (8x); "what is the end of your desired annual base salary range? (p" => `salary_numeric` (7x)
- Known blockers/gates: Missing required field: Resume; CAPTCHA/anti-bot challenge detected; Your form needs correctionsMissing entry for required field: Where are you currently based?; Missing required field: Tell us a little about why you are interested in this role!; Missing required field: What is the earliest date you can join us?

## job-boards.greenhouse.io
- Attempts: 1225 | Confirmed submissions: 188 | Updated: 2026-12-05T04:17:14.020Z
- Apply entry triggers: external-ats
- Learned field mappings: `city` <= `input#candidate-location` ("Location (City)*"); `country` <= `input#country` ("Country*"); `first_name` <= `input#preferred_name` ("Preferred First Name"); `first_name` <= `input#first_name` ("First Name*"); `country` <= `input#question_9273449005` ("Country*"); `visa_sponsorship` <= `input#question_32540646003` ("Are you legally authorized to work in the United Kingdom for"); `visa_sponsorship` <= `input#question_32540647003` ("Will you now or in the future require sponsorship for employ"); `last_name` <= `input#last_name` ("Last Name*"); `full_name` <= `input#question_63427620` ("Legal Name (if different than above)"); `linkedin` <= `input#question_63427621` ("Would you like to include your LinkedIn profile, personal we")
- Auto-learned failure fixes: "how would you describe your gender?" => `eeo_decline` (63x); "how did you hear about us?" => `source_channel` (62x); "race" => `eeo_decline` (44x); "school" => `education_school` (34x); "degree" => `education_degree` (32x); "how did you hear about fanatics?" => `source_channel` (27x); "what is your right to work status in the job location?" => `location_city` (22x); "do you need visa sponsorship to work in this location?" => `location_city` (21x)
- Known blockers/gates: Missing required field: Location (City)*; Missing required field: Are you comfortable to undertake a minimum of 30-40 outbound; Missing required field: This position is based in Sweden. Are you located in this lo; Missing required field: First Name*; Missing required field: Last Name*

## jobs.lever.co
- Attempts: 221 | Confirmed submissions: 0 | Updated: 2026-12-04T20:59:40.984Z
- Apply entry triggers: ATTACH RESUME/CV, lever:/apply, Jobs powered by
- Learned field mappings: `portfolio` <= `input[name="urls[Portfolio]"]` ("Portfolio URL"); `github` <= `input[name="urls[GitHub]"]` ("GitHub URL"); `linkedin` <= `input[name="urls[LinkedIn]"]` ("LinkedIn URL"); `current_employer` <= `input[name="org"]` ("Current company"); `phone` <= `input[name="phone"]` ("Phone ✱"); `email` <= `input[name="email"]` ("Email✱"); `full_name` <= `input[name="name"]` ("Full name✱"); `full_name` <= `input[name="eeo[disabilitySignature]"]` ("Name")
- Auto-learned failure fixes: "location" => `location_city` (2x); "opportunitylocationid" => `location_city` (1x)
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Post-submit interactive CAPTCHA/anti-bot challenge detected; File exceeds the maximum upload size of 100MB. Please try a smaller size.; Post-repair interactive CAPTCHA/anti-bot challenge detected; Missing required field: email

## job-boards.eu.greenhouse.io
- Attempts: 188 | Confirmed submissions: 35 | Updated: 2026-12-05T04:16:05.846Z
- Apply entry triggers: Greenhouse, Create alert
- Learned field mappings: `language_question` <= `input#question_9664390101` ("What level of German can you communicate at (written and spo"); `city` <= `input#candidate-location` ("Location (City)*"); `source` <= `input#question_7338108101` ("How did you find out about this job opportunity?*"); `country` <= `input#question_9664391101` ("Do you reside in the country where this role is listed? *"); `country` <= `input#question_9664392101` ("Are you authorized to work in the country you're applying fo"); `country` <= `input#question_9534141101` ("Country / Place of Residence*"); `country` <= `input#question_9534159101` ("Country / Place of Residence*"); `source` <= `input#question_7338165101` ("How did you find out about this job opportunity?*"); `visa_sponsorship` <= `input#question_9664394101` ("What is your current type of work permit?"); `language_question` <= `input#question_8437458101` ("What is your English language skill level?*")
- Auto-learned failure fixes: "country / place of residence" => `location_city` (26x); "do you require relocation support to join us in norway?" => `location_city` (12x); "how did you hear about cato networks? (multiple choice)" => `source_channel` (8x); "school" => `education_school` (8x); "degree" => `education_degree` (8x); "discipline" => `education_discipline` (8x); "how did you hear about this opening?" => `source_channel` (8x); "contact preferences: phone" => `phone` (8x)
- Known blockers/gates: Missing required field: This role involves regular global travel and spending extend; Missing required field: What are your base salary expectations for this role?*; CAPTCHA/anti-bot challenge detected; Missing required field: GitHub profile*; Missing required field: GDPR information*

## apply.workable.com
- Attempts: 110 | Confirmed submissions: 11 | Updated: 2026-12-04T20:49:43.769Z
- Apply entry triggers: Application, Bewerbung, workable:/apply/, HelpSVGs not supported by this browser.
- Learned field mappings: `country` <= `input#country` ("country"); `city` <= `input#city` ("city"); `summary_question` <= `textarea#summary` ("Summary (Optional)"); `current_title` <= `input#headline` ("Headline (Optional)"); `cover_letter` <= `textarea#cover_letter` ("Cover letter (Optional)"); `headline` <= `input#headline` ("Headline (Optional)"); `notice_period` <= `input#CA_43664` ("*What is your current notice period or availability to start"); `notice_period` <= `input#QA_12765539` ("*What is your notice period?"); `notice_period` <= `textarea#CA_12152` ("*Notice Period"); `notice_period` <= `input#QA_12882486` ("*What is your notice period?")
- Known blockers/gates: Missing required field: SVGs not supported by this browser.; Missing required field: CA_19722; Missing required field: CA_33475; Missing required field: email

## careers.vinted.com
- Attempts: 74 | Confirmed submissions: 0 | Updated: 2026-12-03T04:47:56.258Z
- Learned field mappings: `email` <= `input[name="email"]` ("Your email"); `cover_letter` <= `textarea[name="cover_letter_text"]` ("Cover Letter *"); `linkedin` <= `input[name="question_9069068101"]` ("LinkedIn Profile"); `linkedin` <= `input[name="question_9194646101"]` ("LinkedIn Profile"); `linkedin` <= `input[name="question_10171774101"]` ("LinkedIn Profile"); `first_name` <= `input[name="first_name"]` ("First Name *"); `last_name` <= `input[name="last_name"]` ("Last Name *"); `first_name` <= `input[name="preferred_name"]` ("Preferred First Name"); `phone` <= `input[name="phone"]` ("Phone *"); `linkedin` <= `input[name="question_6185655101"]` ("LinkedIn Profile")
- Known blockers/gates: This field is required

## www.arbeitnow.com
- Attempts: 61 | Confirmed submissions: 58 | Updated: 2026-12-05T04:16:18.655Z
- Apply entry triggers: Apply Now, arbeitnow:/apply
- Learned field mappings: `email` <= `input[name="emailAddress"]` ("Enter your email"); `last_name` <= `input#last_name` ("Last name")

## jobs.eu.lever.co
- Attempts: 43 | Confirmed submissions: 0 | Updated: 2026-12-03T22:21:03.281Z
- Apply entry triggers: ATTACH RESUME/CV
- Learned field mappings: `linkedin` <= `input[name="urls[LinkedIn]"]` ("LinkedIn URL"); `full_name` <= `input[name="name"]` ("Full name✱"); `github` <= `input[name="urls[GitHub]"]` ("GitHub URL"); `portfolio` <= `input[name="urls[Portfolio]"]` ("Portfolio URL"); `phone` <= `input[name="phone"]` ("Phone ✱"); `email` <= `input[name="email"]` ("Email✱"); `current_employer` <= `input[name="org"]` ("Current company")
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Post-submit interactive CAPTCHA/anti-bot challenge detected; File exceeds the maximum upload size of 100MB. Please try a smaller size.; Post-repair interactive CAPTCHA/anti-bot challenge detected; Missing required field: cards[902e9dc0-666b-4429-9693-0d79f00781d9][field0]

## www.epicgames.com
- Attempts: 40 | Confirmed submissions: 0 | Updated: 2026-12-04T05:26:06.484Z
- Apply entry triggers: Apply for this position
- Learned field mappings: `country` <= `input#phoneCountry` ("Country⁠*⁠:"); `source` <= `input#react-select-4-input` ("How did you hear about this job posting?⁠*⁠:"); `visa_sponsorship` <= `input#react-select-5-input` ("Do you now, or will you in the future, require sponsorship f"); `school` <= `input#react-select-8-input` ("School⁠⁠⁠⁠:"); `degree` <= `input#react-select-9-input` ("Degree⁠⁠⁠⁠:"); `discipline` <= `input#react-select-10-input` ("Discipline⁠⁠⁠⁠:"); `affirmative_policy` <= `input#react-select-6-input` ("I acknowledge that I have read and understand the Epic Games"); `affirmative_policy` <= `input#react-select-7-input` ("I confirm all answers provided by me within this application"); `affirmative_policy` <= `input#react-select-8-input` ("I acknowledge that I have read and understand the Epic Games"); `affirmative_policy` <= `input#react-select-9-input` ("I confirm all answers provided by me within this application")
- Auto-learned failure fixes: "educations[0].end_date.year" => `education_year` (1x)
- Known blockers/gates: Missing required field: educations[0].start_date.year; Missing required field: educations[0].end_date.year

## www.bayt.com
- Attempts: 40 | Confirmed submissions: 0 | Updated: 2026-11-28T19:36:02.078Z
- Apply entry triggers: Easy Apply
- Learned field mappings: `country` <= `input#mobPhoneAreaCode__r` ("Select country"); `phone` <= `input#JsMiniRegistrationForm_mobPhone` ("Mobile number *")
- Known blockers/gates: Post-submit interactive CAPTCHA/anti-bot challenge detected; CAPTCHA/anti-bot challenge detected

## career.quantum-systems.com
- Attempts: 36 | Confirmed submissions: 3 | Updated: 2026-12-03T04:50:19.158Z
- Apply entry triggers: recruitee:/c/new
- Learned field mappings: `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7798702\.content-radix-\:R22qnl9r6l\:` ("Earliest possible start date *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7795648\.content-radix-\:R22qnl9r6l\:` ("Earliest possible start date *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7406489\.content-radix-\:R22qnl9r6l\:` ("Earliest possible start date *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7613573\.content-radix-\:R22qnl9r6l\:` ("Earliest possible start date *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.6972955\.content-radix-\:R22qnl9r6l\:` ("Earliest possible start date *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7629254\.content-radix-\:R22qnl9r6l\:` ("Earliest possible start date *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7804435\.content-radix-\:R22qnl9r6l\:` ("Earliest possible start date *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7135972\.content-radix-\:R22qnl9r6l\:` ("Earliest possible start date *")
- Auto-learned failure fixes: "desired annual salary incl. all allowances" => `salary_numeric` (10x); "earliest possible start date" => `date_or_immediate` (8x); "please name all citizenships you have" => `citizenship` (8x); "phone number" => `phone` (2x)
- Known blockers/gates: Invalid file type; Missing required field: Full name *; Missing required field: Email address *; Missing required field: Photo; Missing required field: CV or resume *

## careers.bunq.com
- Attempts: 31 | Confirmed submissions: 0 | Updated: 2026-11-29T14:14:54.461Z
- Apply entry triggers: Apply now
- Learned field mappings: `language_question` <= `select#input-q_4483582-r3d` ("How do you assess your writing and speaking English skills?*"); `language_question` <= `select#input-q_4483703-r45` ("How would you rate your practical proficiency with building "); `language_question` <= `select#input-q_4483594-r48` ("Please indicate your proficiency in Dutch (speaking, reading"); `language_question` <= `select#input-q_4483582-r3c` ("How do you assess your writing and speaking English skills?*"); `language_question` <= `select#input-q_4483703-r44` ("How would you rate your practical proficiency with building "); `language_question` <= `select#input-q_4483594-r47` ("Please indicate your proficiency in Dutch (speaking, reading"); `language_question` <= `select#input-q_4483582-r35` ("How do you assess your writing and speaking English skills?*"); `language_question` <= `select#input-q_4483703-r3t` ("How would you rate your practical proficiency with building "); `language_question` <= `select#input-q_4483594-r40` ("Please indicate your proficiency in Dutch (speaking, reading"); `language_question` <= `select#input-q_4483582-r2e` ("How do you assess your writing and speaking English skills?*")
- Known blockers/gates: This field is required; Missing required field: Which visa situation fits you best?*; Missing required field: How do you assess your writing and speaking English skills?*; Missing required field: Do you agree and confirm with the above mentioned terms (con; Missing required field: How do you usually approach your work, its impact, and solvi

## tytantechnologiesgmbh.recruitee.com
- Attempts: 27 | Confirmed submissions: 1 | Updated: 2026-12-04T03:46:00.770Z
- Apply entry triggers: recruitee:/c/new
- Learned field mappings: `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7735422\.content-radix-\:R26qnl9r6l\:` ("What is your earliest possible start date? *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7735371\.content-radix-\:R26qnl9r6l\:` ("What is your earliest possible start date? *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7797922\.content-radix-\:R26qnl9r6l\:` ("What is your earliest possible start date? *"); `citizenship` <= `input#input-candidate\.openQuestionAnswers\.7735426\.content-radix-\:R2eqnl9r6l\:` ("What is your nationality? *"); `visa_sponsorship` <= `input#input-candidate\.openQuestionAnswers\.7735373\.content-radix-\:R2aqnl9r6l\:` ("What type of work permit do you have to work in Germany? *"); `citizenship` <= `input#input-candidate\.openQuestionAnswers\.7735375\.content-radix-\:R2eqnl9r6l\:` ("What is your nationality? *"); `visa_sponsorship` <= `input#input-candidate\.openQuestionAnswers\.7797924\.content-radix-\:R2aqnl9r6l\:` ("What type of work permit do you have to work in Germany? *"); `citizenship` <= `input#input-candidate\.openQuestionAnswers\.7797926\.content-radix-\:R2eqnl9r6l\:` ("What is your nationality? *"); `visa_sponsorship` <= `input#input-candidate\.openQuestionAnswers\.7735424\.content-radix-\:R2aqnl9r6l\:` ("What type of work permit do you have to work in Germany? *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7815209\.content-radix-\:R26qnl9r6l\:` ("What is your earliest possible start date? *")
- Auto-learned failure fixes: "what is your salary expectation?" => `salary_numeric` (10x); "what is your earliest possible start date?" => `date_or_immediate` (10x); "what is your nationality?" => `citizenship` (10x); "phone number" => `phone` (1x)
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Request Blocked You have been blocked. If you believe this in error, please go to support.indeed.com and reference the f; Missing required field: Full name *; Missing required field: Email address *; Missing required field: What makes you a strong fit for this position? (Max 3 senten

## ecommerce.nijobs.com
- Attempts: 24 | Confirmed submissions: 0 | Updated: 2026-11-28T15:05:32.122Z
- Learned field mappings: `first_name` <= `input#firstname-contactFormRecruiters` ("* First name"); `last_name` <= `input#lastname-contactFormRecruiters` ("* Last name"); `email` <= `input#emailaddress-contactFormRecruiters` ("* Email address"); `phone` <= `input#telephone-contactFormRecruiters` ("* Phone number")
- Auto-learned failure fixes: "* phone number" => `phone` (35x)
- Known blockers/gates: pa5900001 is loaded.; !Please select a job option; !Please enter your Company name; !Enter first name; !Enter last name

## 8advisory.recruitee.com
- Attempts: 23 | Confirmed submissions: 17 | Updated: 2026-12-04T02:09:59.478Z
- Apply entry triggers: recruitee:/c/new
- Auto-learned failure fixes: "numéro de téléphone" => `phone` (3x)
- Known blockers/gates: Post-repair interactive CAPTCHA/anti-bot challenge detected; Ce champ est requis et ne peut pas être laissé vide.; Missing required field: Numéro de téléphone *; Cette adresse e-mail est invalide. Veuillez entrer une adresse e-mail valide (par exemple, name@example.com).; Missing required field: Adresse e-mail *

## deintraumjobwartet.recruitee.com
- Attempts: 21 | Confirmed submissions: 2 | Updated: 2026-11-27T14:46:15.750Z
- Apply entry triggers: recruitee:/c/new
- Learned field mappings: `email` <= `input#input-candidate\.openQuestionAnswers\.7418452\.content-radix-\:Rmqnl9r6l\:` ("In welchem dieser Bereiche bringst du Erfahrung mit? Active ")
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Missing required field: Vor- und Nachname *; Missing required field: E-Mail-Adresse *; Dieses Feld ist erforderlich und darf nicht leer gelassen werden.; Missing required field: Telefonnummer *

## baeckergoertz.recruitee.com
- Attempts: 16 | Confirmed submissions: 1 | Updated: 2026-11-27T13:11:06.578Z
- Apply entry triggers: recruitee:/c/new
- Auto-learned failure fixes: "bitte geben sie uns ihre gehaltvorstellung an?" => `salary_numeric` (6x)
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Dieses Feld ist erforderlich und darf nicht leer gelassen werden.; Missing required field: Bitte laden Sie hier Ihre Zeugnisse / Arbeitsproben hoch *; Post-repair interactive CAPTCHA/anti-bot challenge detected; Missing required field: Lebenslauf *

## www.arbeitnow.ch
- Attempts: 16 | Confirmed submissions: 16 | Updated: 2026-12-04T21:11:20.829Z
- Apply entry triggers: Apply Now, arbeitnow:/apply
- Learned field mappings: `email` <= `input[name="emailAddress"]` ("Enter your email")

## www.teneo.com
- Attempts: 16 | Confirmed submissions: 1 | Updated: 2026-11-27T12:09:09.639Z

## jobs.channable.com
- Attempts: 16 | Confirmed submissions: 1 | Updated: 2026-11-27T14:44:12.227Z
- Apply entry triggers: recruitee:/c/new
- Learned field mappings: `full_name` <= `input#input-candidate\.name-radix-\:r7\:` ("Full name *"); `source` <= `input#input-candidate\.openQuestionAnswers\.7793857\.content-radix-\:rl\:` ("How did you find out about Channable? *"); `visa_sponsorship` <= `input#input-candidate\.openQuestionAnswers\.7793859\.content-radix-\:rn\:` ("If you selected valid work permit, please specify which type"); `city` <= `input#input-candidate\.openQuestionAnswers\.7793860\.content-radix-\:ro\:` ("Where do you live? (City) *")
- Auto-learned failure fixes: "where do you live? (city)" => `location_city` (30x); "please share your annual gross salary expectations including" => `salary_numeric` (30x); "phone number" => `phone` (8x)
- Known blockers/gates: Missing required field: Full name *; Missing required field: Email address *; Missing required field: How did you find out about Channable? *; Missing required field: Where do you live? (City) *; Missing required field: Please share your annual gross salary expectations including

## wellfound.com
- Attempts: 16 | Confirmed submissions: 0 | Updated: 2026-11-29T14:27:44.497Z
- Apply entry triggers: Apply Now, Apply
- Learned field mappings: `years_experience_question` <= `input#react-select-form-input--yearsOfExperience-input` ("Years of experience*Select"); `cover_letter` <= `textarea#form-input--userNote` ("Cover letter")

## www.karriere.at
- Attempts: 14 | Confirmed submissions: 0 | Updated: 2026-11-29T09:05:37.581Z
- Apply entry triggers: Jetzt bewerben, smart bewerben, apply-link, financejobs.at
- Known blockers/gates: CAPTCHA/anti-bot challenge detected

## globalsurvivorsfund1.recruitee.com
- Attempts: 14 | Confirmed submissions: 0 | Updated: 2026-12-04T05:14:26.780Z
- Apply entry triggers: recruitee:/c/new
- Learned field mappings: `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7801366\.content-radix-\:R16qnl9r6l\:` ("What is your earliest start date *"); `cover_letter` <= `textarea#input-candidate\.openQuestionAnswers\.7801367\.content-radix-\:R18qnl9r6l\:` ("Additional information (optional)"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7832210\.content-radix-\:R2iqnl9r6l\:` ("Earliest start date *"); `language_question` <= `textarea#input-candidate\.openQuestionAnswers\.7832207\.content-radix-\:R2cqnl9r6l\:` ("Are you proficient with Kobo, ODK, CommCare or similar platf"); `cover_letter` <= `textarea#input-candidate\.openQuestionAnswers\.7832212\.content-radix-\:R2mqnl9r6l\:` ("Additional information (optional)")
- Auto-learned failure fixes: "what is your earliest start date" => `date_or_immediate` (4x)
- Known blockers/gates: This field is required and can not be left empty.; Missing required field: What is your earliest start date *; Network error.; Missing required field: Cover letter *; Missing required field: Full name *

## gridscale.recruitee.com
- Attempts: 13 | Confirmed submissions: 1 | Updated: 2026-11-27T11:18:58.401Z
- Learned field mappings: `source` <= `textarea#input-candidate\.openQuestionAnswers\.7793397\.content-radix-\:R12qnldr6l\:` ("Describe a real solution you personally built or owned that ")
- Auto-learned failure fixes: "what is the earliest date you would be available to start?" => `date_or_immediate` (4x); "what are your salary expectations?" => `salary_numeric` (4x)
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Post-repair interactive CAPTCHA/anti-bot challenge detected

## cigusgmbh.recruitee.com
- Attempts: 13 | Confirmed submissions: 0 | Updated: 2026-11-27T14:40:48.919Z
- Auto-learned failure fixes: "candidate.agreements.1.consent" => `affirmative_policy` (18x); "candidate.agreements.2.consent" => `affirmative_policy` (18x)
- Known blockers/gates: Dieses Feld ist erforderlich und darf nicht leer gelassen werden.; Missing required field: Allgemeine Anrede *; Missing required field: candidate.agreements.1.consent; Missing required field: candidate.agreements.2.consent

## companiongroupltd.recruitee.com
- Attempts: 12 | Confirmed submissions: 5 | Updated: 2026-12-03T04:40:47.618Z
- Apply entry triggers: recruitee:/c/new
- Learned field mappings: `language_question` <= `textarea#input-candidate\.openQuestionAnswers\.7800439\.content-radix-\:R1cqnl9r6l\:` ("What is your level of English? *")
- Known blockers/gates: CAPTCHA/anti-bot challenge detected; Post-submit interactive CAPTCHA/anti-bot challenge detected; Missing required field: Full name *; Missing required field: Email address *; Missing required field: CV or resume *

## repscorecrutement.recruitee.com
- Attempts: 12 | Confirmed submissions: 4 | Updated: 2026-12-03T00:36:02.885Z
- Apply entry triggers: recruitee:/c/new
- Learned field mappings: `full_name` <= `input#input-candidate\.name-radix-\:R197l9r6l\:` ("Nom complet *"); `email` <= `input#input-candidate\.email-radix-\:R1h7l9r6l\:` ("Adresse e-mail *")
- Auto-learned failure fixes: "numéro de téléphone" => `phone` (2x)
- Known blockers/gates: Cette adresse e-mail est invalide. Veuillez entrer une adresse e-mail valide (par exemple, name@example.com).; Ce champ est requis et ne peut pas être laissé vide.; Missing required field: Adresse e-mail *; Missing required field: Numéro de téléphone *

## cbsconsulting.recruitee.com
- Attempts: 11 | Confirmed submissions: 0 | Updated: 2026-11-27T16:43:24.105Z
- Apply entry triggers: recruitee:/c/new, external-ats
- Learned field mappings: `email` <= `input#input-candidate\.email-radix-\:R1h7l9r6l\:` ("E-Mail-Adresse *")
- Known blockers/gates: Missing required field: Vor- und Nachname *; Missing required field: E-Mail-Adresse *; Missing required field: candidate.openQuestionAnswers.6184794.flag; Dieses Feld ist erforderlich und darf nicht leer gelassen werden.; Missing required field: Allgemeine Anrede *

## go-e.com
- Attempts: 11 | Confirmed submissions: 0 | Updated: 2026-11-27T14:37:09.313Z
- Learned field mappings: `linkedin` <= `input#greenhouse-3587-linkedin` ("LinkedIn")
- Known blockers/gates: Missing required field: CV (max. 5 MB) *; Missing required field: E-Mail; Missing required field: FieldsElement--privacyText-checkbox

## jobs.trustflight.io
- Attempts: 10 | Confirmed submissions: 1 | Updated: 2026-11-27T13:10:47.955Z
- Apply entry triggers: recruitee:/c/new
- Known blockers/gates: Request Blocked You have been blocked. If you believe this in error, please go to support.indeed.com and reference the f; CAPTCHA/anti-bot challenge detected; Post-repair interactive CAPTCHA/anti-bot challenge detected

## www.jobbird.com
- Attempts: 10 | Confirmed submissions: 3 | Updated: 2026-11-28T12:58:42.409Z
- Known blockers/gates: Deze vacaturemailing bestaat al.

## fortius.recruitee.com
- Attempts: 9 | Confirmed submissions: 1 | Updated: 2026-11-27T14:49:10.797Z
- Apply entry triggers: recruitee:/c/new
- Learned field mappings: `email` <= `input#input-candidate\.email-radix-\:R1h7l9r6l\:` ("Email address *")
- Known blockers/gates: Request Blocked You have been blocked. If you believe this in error, please go to support.indeed.com and reference the f; CAPTCHA/anti-bot challenge detected; Missing required field: Full name *; Missing required field: Email address *; Post-repair interactive CAPTCHA/anti-bot challenge detected

## careers.distribusion.com
- Attempts: 9 | Confirmed submissions: 0 | Updated: 2026-11-27T14:36:26.396Z
- Apply entry triggers: recruitee:/c/new
- Learned field mappings: `country` <= `input#input-candidate\.openQuestionAnswers\.7742243\.content-radix-\:R4hlfa9r6l\:` ("Where are you currently based? Example: city, country *"); `notice_period` <= `input#input-candidate\.openQuestionAnswers\.7742247\.content-radix-\:R51lfa9r6l\:` ("What is your current notice period? or When could you start ")
- Auto-learned failure fixes: "transgender" => `eeo_decline` (6x); "where are you currently based? example: city, country" => `location_city` (2x); "what is your annual base salary range expectation for this r" => `salary_numeric` (2x)
- Known blockers/gates: This field is required and can not be left empty.; Missing required field: CV or resume *; Missing required field: candidate.openQuestionAnswers.7742253.flag; Missing required field: Man; Missing required field: Woman

## bsisoftware.recruitee.com
- Attempts: 8 | Confirmed submissions: 0 | Updated: 2026-11-27T14:47:09.377Z
- Apply entry triggers: recruitee:/c/new
- Learned field mappings: `city` <= `textarea#input-candidate\.openQuestionAnswers\.7612409\.content-radix-\:Riqnl9r6l\:` ("Ist es dir möglich 2-3 Tage vor Ort an unserem Standort zu a")
- Known blockers/gates: Missing required field: Vor- und Nachname *; Missing required field: E-Mail-Adresse *; Missing required field: Ist es dir möglich 2-3 Tage vor Ort an unserem Standort zu a; Request Blocked You have been blocked. If you believe this in error, please go to support.indeed.com and reference the f; Dieses Feld ist erforderlich und darf nicht leer gelassen werden.

## karriere.evolve-digital.de
- Attempts: 8 | Confirmed submissions: 0 | Updated: 2026-11-27T14:40:09.896Z
- Apply entry triggers: recruitee:/c/new
- Auto-learned failure fixes: "gehaltsvorstellung: welches brutto-monatsgehalt stellst du d" => `salary_numeric` (2x)
- Known blockers/gates: Dieses Feld ist erforderlich und darf nicht leer gelassen werden.; Missing required field: Foto *; Missing required field: Lebenslauf *

## careers.nebius.com
- Attempts: 8 | Confirmed submissions: 0 | Updated: 2026-12-04T20:19:49.219Z
- Apply entry triggers: Kickstart your career with our Early Talent Program. Apply n
- Learned field mappings: `first_name` <= `input#apply-first_name` ("First Name * (required)"); `last_name` <= `input#apply-last_name` ("Last Name * (required)"); `linkedin` <= `input#apply-question_10162884101` ("LinkedIn Profile"); `linkedin` <= `input#apply-question_9996826101` ("LinkedIn Profile"); `linkedin` <= `input#apply-question_9655424101` ("LinkedIn Profile"); `first_name` <= `input#apply-preferred_name` ("Preferred First Name"); `linkedin` <= `input#apply-question_8122799101` ("LinkedIn Profile")
- Known blockers/gates: This field is required; Please complete the verification challenge; Delivery Director at Nebius; Post-submit interactive CAPTCHA/anti-bot challenge detected

## careers.breedongroup.com
- Attempts: 8 | Confirmed submissions: 0 | Updated: 2026-11-29T11:18:20.511Z
- Apply entry triggers: Apply Now
- Learned field mappings: `first_name` <= `input#town` ("First Name"); `first_name` <= `input#postcode` ("First Name"); `first_name` <= `input#address2` ("First Name"); `first_name` <= `input#address1` ("First Name"); `citizenship` <= `input#application_form_equality_monitoring_nationality` ("Nationality")
- Known blockers/gates: Missing required field: (Required) Allow us to process your personal information. *

## clearedjobs.net
- Attempts: 8 | Confirmed submissions: 0 | Updated: 2026-11-29T11:30:23.722Z
- Learned field mappings: `city` <= `input[name="city_state_zip"]` ("City, state or zip code")
- Known blockers/gates: × Nationwide and Remote jobs are not shown; Something went wrong on our end. Try again in a few minutes, or contact support if it keeps happening.

## join.com
- Attempts: 8 | Confirmed submissions: 8 | Updated: 2026-12-04T21:08:51.971Z
- Apply entry triggers: Jetzt bewerben

## clockworkpeople.se
- Attempts: 7 | Confirmed submissions: 0 | Updated: 2026-11-27T08:38:43.770Z
- Learned field mappings: `phone` <= `input#people_phone` ("Telefon"); `phone` <= `input#interest_phone` ("Telefon"); `first_name` <= `input#interest_firstname` ("Förnamn*"); `last_name` <= `input#interest_lastname` ("Efternamn*"); `email` <= `input#interest_email` ("Email*"); `first_name` <= `input#people_firstname` ("Förnamn*"); `last_name` <= `input#people_lastname` ("Efternamn*")
- Known blockers/gates: No employer application form detected; Missing required field: Jag har tagit del av vår integritetspolicy *; Missing required field: Jag har tagit del av vår integritetspolicy
