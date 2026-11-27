---
name: multilingual-page-translator
description: Universal 20+ language web page, ATS form label, button, cookie-banner, screening-question, and confirmation-page translator for autonomous job applications across Türkiye, Europe, UK, US, and Global portals.
license: MIT
metadata:
  author: jobtex-finder
  version: "2.0.0"
  category: browser-automation
---

# Universal Multilingual Page & Form Translator Skill

## Supported Languages (20+)
Turkish (`tr`), English (`en`), German (`de`), French (`fr`), Spanish (`es`), Italian (`it`), Portuguese (`pt`), Dutch (`nl`), Swedish (`sv`), Norwegian (`no`), Danish (`da`), Finnish (`fi`), Polish (`pl`), Czech (`cs`), Slovak (`sk`), Greek (`el`), Lithuanian (`lt`), Romanian (`ro`), Hungarian (`hu`), Arabic (`ar`), and Japanese (`ja`).

## Capabilities
1. **Cookie & GDPR Banner Dismissal**: Recognizes consent triggers across all supported languages (e.g., Turkish `Tümünü Kabul Et` / `Kabul Et`, German `Alle akzeptieren`, French `Tout accepter`, Swedish `Acceptera alla`, Greek `Αποδοχή όλων`).
2. **Apply & Submit Trigger Translation**: Maps localized Apply/Submit buttons (`Başvur`, `Hemen Başvur`, `Başvuruyu Gönder`, `Jetzt bewerben`, `Bewerbung absenden`, `Postuler`, `Skicka ansökan`, `Solliciteren`, `Invia candidatura`, `Enviar solicitud`, `Aplikuj`, `Odeslat`).
3. **Form Field Semantic Mapping (`learnedFormSkill.ts`)**: Translates localized form labels (`Ad`, `Soyad`, `E-posta`, `Telefon`, `Şehir`, `Ülke`, `Özgeçmiş`, `Ön Yazı`, `Vorname`, `Nachname`, `Prénom`, `Nom`, `Nombre`, `Apellido`, `Förnamn`, `Efternamn`, `Imię`, `Nazwisko`, `Όνομα`, `Επώνυμο`) into verified candidate profile keys without fabricating data.
4. **Truthful Screening & Yes/No Translation**: Translates localized Yes/No/Decline options (`Evet`/`Hayır`, `Ja`/`Nein`, `Oui`/`Non`, `Sí`/`No`, `Sim`/`Não`, `Tak`/`Nie`, `Ano`/`Ne`, `Ναι`/`Όχι`) and answers location/work-authorization questions strictly truthfully from the candidate's verified profile.
5. **Login-Wall & Confirmation Verification**: Detects login-required portals (`Giriş Yap & Başvur`, `Sign in to apply`, `Anmelden`) cleanly so operators can authenticate once via `/browser` Sessions, and verifies submission receipts across all supported languages (`Başvurunuz alınmıştır`, `Application submitted`, `Eingangsbestätigung`, `Candidature enregistrée`, `Ansökan mottagen`).
