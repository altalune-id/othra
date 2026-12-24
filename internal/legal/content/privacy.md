---
title: Privacy Policy
updated: 2026-12-24
---

> This document is published in English only. The console around it is translated; this text is not.

This policy explains what Othra stores, who receives it, how long we keep it, and how you take it out or delete it. It follows Indonesia's Personal Data Protection Law (Law No. 27 of 2022). "We" means the operator of Othra, an individual working under the altalune.id name.

## 1. Who is responsible

There are two roles, and they depend on the data.

- **Your account data** (section 2, first list), if you use the console: we decide how it is used, so we are its controller.
- **The data of your end users**: the people who sign in to your apps through your project's sign-in pages. You, or your organization, decide who signs in, why, and what your apps receive, so you are the controller and we process that data for you. We use it only to run Othra for you, to keep it secure, and as the law requires. You are responsible for telling your end users how their data is used and for having a lawful basis to process it. If one of them asks us about their data, we pass the request to you and help you answer it.

If you signed in to an app through Othra and want to know about your data, ask the owner of that app first.

## 2. What we store

About you, if you use the console:

- your email address, display name, picture link and language, the identity you signed in with, when you last signed in, whether your account is suspended, and a hash of your password if you set one;
- when you accepted these terms and this policy, and which versions;
- the organizations and projects you belong to, your role in each and any limit set for you or your organization;
- invites, which hold the invited email address and can be accepted for 7 days. When you sign in, we show you the invites waiting for your verified email address;
- API key names, scopes, expiry and last-used times; we keep only a hash of each key, never the key itself;
- your console sessions, which end after 24 hours by default;
- because the console signs you in through Othra's own sign-in pages, the sign-in data listed below for end users.

What you set up:

- your organizations and projects, with each project's name, colors, logo and support email, and the terms and privacy links you enter;
- your applications and APIs: their names, redirect addresses, scopes and hashed secrets;
- your Google sign-in credentials, your webhooks and each project's signing keys.

About your end users, as your processor:

- email address, whether it was verified, name and last sign-in time;
- when they use Google: the Google account ID, email address and whether Google verified it. We do not keep Google access or refresh tokens;
- sign-in links: the email address and the IP address that asked for the link;
- sign-in sessions: the browser's user agent and the times it was used;
- when they accept your project's terms, or allow an application to access their data: the versions or scopes, the time, the IP address and the browser's user agent;
- grants, tokens and personal tokens: the application, scopes and times. We keep only hashes of tokens.

For webhooks: each webhook's address and chosen events, a copy of each event sent, and a log of each delivery attempt with the receiver's response. Events name invites and members, with their email addresses and, for members, names.

Activity records: a record of security changes and staff actions. It covers support visits, members and roles, invites, API keys, organization settings, applications, APIs, sign-in providers, signing key changes, ending an end user's access, suspensions and limit changes. Each record holds who acted (their account or API key, and their email address), what was changed, when, a request ID, the reason where one is required, and details such as an email address, a name or a role. It holds no IP address and no browser details.

For email: we send sign-in links, invites, password reset and password change notices, notices that your role changed or that you were removed from an organization, and notices to owners that staff opened a support visit. We keep each message only while it waits to be sent.

Technical data: error and operational logs, kept by our hosting provider. To stop abuse we count requests per IP address, key and account for a short time.

We do not use analytics, advertising or tracking cookies.

## 3. Why we use it

- To run Othra: sign you and your end users in, issue tokens to your applications, deliver webhooks and send email. Basis: our contract with you, and, for end user data, your instructions as controller.
- To keep Othra secure and stop abuse. Basis: our legitimate interest and our legal duties.
- To follow the law and answer lawful requests. Basis: legal obligation.

We never sell your data or use it for advertising.

## 4. Who receives it

- **Your applications and APIs** receive the identity of an end user who signs in to them, such as an ID, email address and name, within the scopes the application was allowed.
- **Google**, when an end user chooses to sign in with Google, under Google's own privacy policy.
- **Your webhook addresses** receive the events you choose.
- **Our service providers**, only to run Othra: Railway (servers, job queue and caches), Neon (database), Cloudflare (network and file storage) and Resend (email).
- **Our staff**, as section 5 describes.
- **Authorities**, when the law requires it.

A project logo you upload is public: anyone with its address can see it.

## 5. Staff access and the activity log

Our staff use an administration area that lists every account (email address, name, dates of creation and last sign-in, suspension, number of organizations) and every organization (its name, projects and owners' email addresses). From there they can suspend an account and change limits.

To see more inside your organization, staff open a support visit. We do this only to answer a support request, to investigate abuse or a security problem, or when the law requires it. A visit needs a written reason and is read-only: staff can view your organization's data, including your end users' records, and cannot change it. It ends after 60 minutes unless staff give a new reason, which starts another 60 minutes. The owners of your organization are emailed when a visit starts. Entering, renewing and leaving a visit are recorded.

Your organization's owners, and members allowed to manage members, can read its records on the Activity page. Suspensions and limit changes made by our staff are recorded on our side and do not appear there. Records cannot be edited or deleted through Othra.

Staff who run our servers and database can technically reach the data stored there, and use that access only for the reasons above and to keep Othra running.

## 6. How long we keep it

Othra keeps most data until you or we delete it.

- **Your account, organizations and projects:** while your account is active, and deleted on request (section 8).
- **End users, their identities, and their records of accepted terms and allowed access:** until the project is deleted, or deleted on request. There is no console button to delete an end user.
- **End user sign-in sessions:** end after 30 days without use and at most after 90 days, unless the operator of a self-hosted Othra sets other times; ended sessions are removed within about an hour.
- **Sign-in links:** work for 15 minutes and are removed within about an hour after that.
- **Grants and tokens:** expired tokens are removed within about an hour; used authorization codes after 24 hours; revoked grants after 7 days.
- **Personal tokens:** removed 30 days after they expire or are revoked.
- **Signing keys:** removed 30 days after they are retired.
- **Console sessions:** removed soon after they end.
- **Email:** the content is erased once the email is sent or fails; the send record is removed after 30 days.
- **Invites, API keys and records of which terms you accepted:** kept while your organization or account exists.
- **Activity records:** not deleted on a timer, and kept after the account or organization they name is deleted, including the email addresses in them.
- **Webhooks:** delivery logs are deleted with their webhook. Copies of events stay until we delete them with the project.
- **Uploaded logos:** removed after you replace or delete them; an upload that is never finished is removed after about 1 hour.
- **Logs:** kept by our hosting provider for a limited time, then deleted.
- **Backups:** deleted data stays in our database provider's backups for a limited time, then it is gone.

We keep data longer only when the law requires it or to settle a dispute.

## 7. Where it is stored

Our providers in section 4 may store and process data outside Indonesia. We use them only for the purposes in this policy and take the steps the law requires to keep your data protected there.

## 8. Your rights

You can ask for a copy of your data, ask us to correct or delete it, withdraw consent you gave us, or object to how we use it. Some of this you can do yourself: in the console, delete applications, APIs, webhooks and sign-in providers, revoke API keys and end user sessions, and remove members; in the account page of a project, disconnect applications and revoke personal tokens. There is no button to delete a project, an organization, an end user or your account: email %CONTACT% and we delete it by hand. Activity records stay, as section 6 says.

For anything else, email %CONTACT% from the address on your account. We may ask you to prove who you are. We answer within 3 x 24 hours, as Indonesian law requires.

You can also complain to Indonesia's personal data protection authority, or to the authority where you live.

## 9. Security and breaches

We protect data with TLS in transit, encryption of stored secrets (signing keys, Google sign-in secrets, webhook secrets, console sessions and queued email), hashing of passwords, API keys and tokens, separation between organizations inside the database, and rate limits. No system is perfectly safe.

If a breach exposes your personal data, we tell you, and the authority where the law requires it, within 3 x 24 hours of finding it. If the breach touches end user data you control, we tell your organization's owners in the same time, so you can tell the people affected.

## 10. Cookies

Othra uses these cookies and no advertising or analytics cookies:

- **Console session** (`othra_sid`): keeps you signed in, for up to 24 hours.
- **Last account** (`othra_last_user`): holds the email address you last signed in with, signed so it cannot be altered, to offer it again. It lasts 90 days, and is cleared when you choose another account.
- **Language** (`othra_lang`): the language you pick, for 1 year.
- **Sign-in pages** (`__Secure-othra_eu`): keeps an end user signed in to a project, for at most 90 days.
- **Short-lived** (`othra_signin`, `othra_invite`, `othra_reset` and other `__Secure-othra_` cookies): protect sign-in forms and carry you through signing in, accepting an invite or resetting a password. Each lasts from a few minutes to as long as the link or invite it belongs to.

The console also keeps your theme and recently opened organizations in your browser's local storage.

## 11. Children

The Othra console is not for anyone under 18. We do not knowingly keep a console account for a child. If you think a child has one, tell us at %CONTACT% and we will delete it.

## 12. Changes

We may update this policy. Each version shows its date at the top of this page. When we publish a new version, Othra asks you to accept it the next time you use the console.

## 13. Contact

Send privacy questions and requests to %CONTACT%.
