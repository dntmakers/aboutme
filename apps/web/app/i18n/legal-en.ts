import type { LegalCopy } from './legal';

export const legalEn: LegalCopy = {
  privacyUpdated: 'Last updated December 27, 2026',
  termsUpdated: 'Last updated December 27, 2026',
  privacyLink: 'Privacy Policy',
  termsLink: 'Terms of Service',
  verifyLink: 'Verify',
  guideLink: 'Connect AI',
  agreement: [
    'By creating an account you confirm you are at least 16 and agree '
    + 'to the ',
    ' and the ',
    '.',
  ],
  privacy: {
    title: 'Privacy Policy',
    description:
      'The aboutme.vn privacy policy: what we collect, what we use it for, '
      + 'the choices you have.',
    intro:
      'aboutme.vn is an open-source resume builder. This page explains '
      + 'what we collect, what we use it for, and the choices you have.',
    operator: {
      text:
        'aboutme.vn is operated by Danny, an individual, on a '
        + 'non-commercial basis in Vietnam.',
      contactLabel: 'Contact',
    },
    sections: [
      {
        heading: 'What we collect',
        items: [
          'Account: your email, your name, and your password, stored only '
          + 'as an Argon2id hash. If you sign in with Google or LinkedIn: '
          + 'your account ID with that provider, your email, and your '
          + 'name.',
          'LinkedIn import: your browser reads the LinkedIn profile PDF '
          + 'you pick. We never receive the file; we store only the '
          + 'resume you create from it.',
          'Content: the resumes you write, with everything you put in them, '
          + 'such as your phone number, email, address, birth year, work '
          + 'history, education, and skills; the photos you upload; the '
          + 'projects in your library; your track entries; and, while a resume '
          + 'is public, the preview image we make from it for link previews.',
          'Community showcase: if you turn it on for a resume, we store '
          + 'when you turned it on and the role you picked.',
          'Feedback on resumes: if you send feedback on someone\'s resume, we '
          + 'store your account ID, the name you type, your comments, which '
          + 'part of the resume each one is about, the resume\'s address, when '
          + 'you saved it, and whether the owner has seen it or marked a '
          + 'comment as done. The resume\'s owner sees the name you typed, '
          + 'your comments and those times. We do not show them your email, '
          + 'your account name or your account ID. Only you and the owner can '
          + 'read the feedback, unless the owner reports it as a serious '
          + 'breach of the Terms of Service. Then we read it to check. If you '
          + 'block someone from sending you feedback, we store their account '
          + 'ID, the name they typed, and when you blocked them. Opening the '
          + 'feedback page records nothing.',
          'Sessions: the browser user-agent and IP address of each session, '
          + 'used for security. Settings → Signed-in devices lists your '
          + 'signed-in devices. A session ends after 30 days without use, and '
          + 'at most 90 days after sign-in. We delete the IP address and '
          + 'browser (user agent) recorded for a sign-in no later than 90 days '
          + 'after that sign-in. Staying signed in does not extend this. The '
          + 'rest of the session record is deleted about 7 days after that '
          + '90-day limit, even if you signed out earlier.',
          'Second factor: your passkey public keys, your authenticator-'
          + 'app secret (encrypted), and hashes of your recovery codes. '
          + 'Passkey counter anomalies are kept for 180 days.',
          'Connected AI assistants: the name, its redirect addresses, the '
          + 'access you granted, and when it was last used. Access '
          + 'tokens are stored only as hashes.',
          'GitHub connection (optional): if you connect GitHub to confirm '
          + 'work on a project, we store your GitHub account ID, your GitHub '
          + 'username, and when you connected. We never store the GitHub '
          + 'access token: it stays in server memory for at most 30 '
          + 'minutes, and we ask GitHub to revoke it when the connection '
          + 'session ends. For each item you attach (a merged pull request, '
          + 'a published release, or a public repository), we store its '
          + 'link, repository name, title, date, and when we checked it. We '
          + 'ask for no permissions on your GitHub account and read only '
          + 'public information.',
          'Ordinary server operational logs do not record request IP '
          + 'addresses or request headers and are kept for up to 30 days.',
          'Attack protection uses your IP address, request time, method, '
          + 'response status, broad route class, and a fixed probe category. '
          + 'Only for unrecognized routes returning 400, 404, or 405, attack '
          + 'alert samples may include the exact escaped target path, without '
          + 'the query, up to 512 bytes. We do not record target paths for '
          + 'known routes, including account, API, and valid public resume '
          + 'routes. Invalid or oversized targets use a fixed category and '
          + 'no path. Queries, headers, and bodies are never included. The '
          + 'request feed stays in RAM; CrowdSec stores attack alert samples '
          + 'and bans, not a full access log. Live records are kept for at '
          + 'most 24 hours. Encrypted database backups in Vietnam may retain '
          + 'earlier records for about five weeks after deletion, under the '
          + 'backup policy below. Backups are used only for disaster recovery. '
          + 'Restored CrowdSec data is discarded before attack protection '
          + 'resumes. None of this data is shared with the CrowdSec community.',
          'Password check: when you set a password, we check whether it '
          + 'has appeared in a known breach using Have I Been Pwned. Only '
          + 'the first 5 characters of its SHA-1 hash are sent, never the '
          + 'password.',
          'Views of public resumes: we count views and keep only daily '
          + 'totals. To tell people from bots, your IP address and '
          + 'browser details are used only in server memory and '
          + 'discarded the same day, and your browser solves a small '
          + 'computing task. Counting uses no cookie.',
          'If a resume owner requires sign-in to view: Google or '
          + 'LinkedIn confirms your account. We ask only for sign-in, not '
          + 'your name or email, so we receive only an account ID from the '
          + 'provider, and we discard it during that sign-in. The owner is '
          + 'not told who you are.',
        ],
      },
      {
        heading: 'Why we use your data',
        paragraphs: [
          'We process your personal data to perform our agreement with you '
          + 'under the Terms of Service: to provide your account and the '
          + 'resumes you create, keep the service secure, and send account '
          + 'emails. Optional features (publishing, requiring sign-in to view, '
          + 'search and AI indexing, the community showcase, sending feedback '
          + 'on someone\'s resume, the GitHub connection, connected AI '
          + 'assistants, a second factor, Google or LinkedIn sign-in) run only '
          + 'when you turn them on, and you can turn them off at any time. '
          + 'Accepting feedback is the exception: it is already on when you '
          + 'publish a resume, and you can turn it off before you publish or '
          + 'at any time after. You can end the agreement by deleting your '
          + 'account.',
          'Viewers of public resumes need no account. When you open a '
          + 'public resume, we use your IP address and browser details to '
          + 'serve the page, stop abuse, and keep bots out of the view '
          + 'count. The result is only a daily total that describes no '
          + 'one. If the owner requires sign-in to view, you choose to '
          + 'sign in to ask to view that resume; we process the account '
          + 'ID only to answer that request.',
        ],
      },
      {
        heading: 'What we don\'t do',
        items: [
          'No ads.',
          'No third-party analytics or advertising trackers. We count '
          + 'views of public resumes only as described above.',
          'We don\'t sell your data or share it for marketing.',
          'Cookies are used only to keep you signed in, to complete '
          + 'Google or LinkedIn sign-in, to hold a pending second-factor '
          + 'sign-in for five minutes, to remember your theme and '
          + 'language, and, when a resume owner requires sign-in to '
          + 'view, to let you view that resume for 7 days.',
          'Browser storage is used to remember: the page to return to after '
          + 'you verify your email (for up to 24 hours); the zoom and editor '
          + 'panel width you chose in the resume editor; whether you closed '
          + 'the free-resume invite (for up to 90 days); and, for the current '
          + 'browser session only (sessionStorage), when a public resume page '
          + 'last reloaded itself, to stop reload loops, and a mark that the '
          + 'browser just switched to another account, so we can tell you '
          + 'once. None of this is sent to our servers.',
          'The site keeps the addresses of pages you visited and their scroll '
          + 'positions in the tab’s session storage so Back returns you to the '
          + 'same place. This stays in your browser for the tab session.',
        ],
      },
      {
        heading: 'Tracks',
        paragraphs: [
          'The entries you write (date, title, text, kind, technologies, '
          + 'links, and any project you attach) are stored in your account, '
          + 'and only you can read them. Tracks have no public page. An AI '
          + 'assistant you connect cannot read or write tracks. An entry you '
          + 'delete is removed from your account at once; database backups '
          + 'keep earlier copies for up to about 5 weeks after that. Tracks '
          + 'are in your data export and are deleted with your account.',
        ],
      },
      {
        heading: 'Public only by your choice',
        paragraphs: [
          'A resume is private until you publish it. Each resume has its own '
          + 'link. A project has a public page only while a public resume '
          + 'shows it. Search engine and AI indexing stays off until you turn '
          + 'it on. When you unpublish, the public link stops working right '
          + 'away. When you delete a resume or change its web address, we keep '
          + 'its old web address reserved for 180 days so no one else can take '
          + 'over your link. The reservation is not linked to your account, '
          + 'and we delete it after the 180 days. When you delete a library '
          + 'project or change its address, we also keep the old address for '
          + '180 days, so an old link does not lead to a different project of '
          + 'yours. That address is linked to your account and is deleted with '
          + 'it if you delete your account sooner.',
          'Public pages are delivered directly from our host in Vietnam. While '
          + 'a resume is public, everything shown on it is public, including '
          + 'your phone number, email, and address, and anyone who can see it '
          + 'can save or screenshot it. By default, viewers can also download '
          + 'the resume\'s PDF; you can turn this off. Avoid putting your home '
          + 'address or sensitive personal data, such as ID numbers or ID card '
          + 'images, health information, religion, or political views, in a '
          + 'public resume.',
          'When anyone shares your public link in a chat app or social '
          + 'network, that service fetches the page\'s title, summary, and '
          + 'preview image (your name, headline, and photo), and may keep '
          + 'its own copy after you unpublish.',
          'Items you attach to a project appear on that project\'s public '
          + 'page with links to GitHub, which can reveal your GitHub '
          + 'username.',
          'The community showcase (aboutme.vn/showcase) lists only resumes '
          + 'whose owners turn on Show in the community showcase. It shows the '
          + 'resume\'s preview image (your name, headline, and photo), its '
          + 'template, language, and the role you picked, with a link to the '
          + 'resume. When you turn the option off, unpublish, or turn on '
          + 'Require sign-in to view, the resume leaves the showcase right '
          + 'away. We ask search engines not to index the showcase, but anyone '
          + 'who visits it can see and copy what it shows.',
        ],
      },
      {
        heading: 'Where your data is stored',
        paragraphs: [
          'Your account, resumes, photos, projects, tracks, and feedback, '
          + 'along with backups and server operational logs, are stored on '
          + 'GreenNode infrastructure in Ho Chi Minh City, Vietnam. Bizfly '
          + 'Email Transaction sends account emails over SMTP. Cloudflare '
          + 'provides authoritative DNS. Every record is DNS-only, with no '
          + 'proxying.',
          'Google (United States) and LinkedIn (United States) provide '
          + 'optional sign-in. When you use one to sign in to your account, '
          + 'you sign in at that provider and we receive your name, email, '
          + 'and account ID. Emails you send us, replies to our account '
          + 'emails, and notices that one could not be delivered (which can '
          + 'include your email address and the original message) are kept '
          + 'in a Google Workspace mailbox.',
          'GitHub (United States) provides the optional GitHub connection. '
          + 'When you connect, you sign in at GitHub and we receive your '
          + 'account ID and username. When you pick items to attach, our '
          + 'server asks GitHub for your public repositories, merged pull '
          + 'requests, and releases, then checks the item you pick or the link '
          + 'you paste. When you choose Check again, it asks GitHub about that '
          + 'item again.',
          'Google or LinkedIn sign-in, the GitHub connection, support '
          + 'email, replies to and failed '
          + 'deliveries of account emails, connected AI services '
          + 'you choose, and foreign services that fetch a public resume '
          + 'link may involve processing outside Vietnam. Password checks '
          + 'use Have I Been Pwned, which receives only the first 5 '
          + 'characters of the password\'s SHA-1 hash.',
        ],
      },
      {
        heading: 'Connected AI assistants',
        paragraphs: [
          'An AI assistant you connect can do only what you allow: read your '
          + 'resumes or the projects in your library and, with write access, '
          + 'create, edit, or delete resumes, photos, and projects. It cannot '
          + 'publish or unpublish, but if it deletes a published resume, that '
          + 'resume\'s link stops working. If it changes or deletes a project '
          + 'shown on a published resume, that change is public at once too. '
          + 'Content the assistant reads goes to the AI service you chose, '
          + 'which may be outside Vietnam. You decide this transfer. You can '
          + 'revoke access at any time in Settings.',
        ],
      },
      {
        heading: 'Your controls',
        paragraphs: [
          'You can export your account data, edit or delete your resumes, '
          + 'projects, and track entries, and delete your account. We keep '
          + 'your account, resumes, photos, projects, and tracks until you '
          + 'delete them or your account. Each resume also keeps earlier '
          + 'versions of its text, contact details, layout, title, and '
          + 'language for up to 30 days, so you can restore them. Text you '
          + 'remove from a resume stays in those versions until they are 30 '
          + 'days old or you delete the resume\'s history in the editor. '
          + 'Deleting a resume or your account deletes its history. The export '
          + 'includes your account profile, your resumes with their history '
          + 'and photos, the projects in your library, your tracks, your '
          + 'GitHub connection, the feedback you sent and received, records of '
          + 'feedback deleted in the last 7 days, and the people you blocked. '
          + 'Email us for session history. You can disconnect GitHub in '
          + 'Settings and choose to keep or remove the items you attached. The '
          + 'connection and its items are deleted with your account.',
          'You can delete feedback you sent or received at any time, and edit '
          + 'feedback you sent while that resume still accepts feedback. We '
          + 'keep feedback for up to 180 days after it was last saved, and '
          + 'delete it earlier when the resume or either person\'s account is '
          + 'deleted. When one of you deletes feedback, its comments are '
          + 'deleted at once. For about 7 days after that we keep a record of '
          + 'the deleted feedback: the sender\'s account ID, the typed name, '
          + 'the resume it was about, the times, and who deleted it. With this '
          + 'record the owner can still block the sender, and the feedback '
          + 'still counts toward the sender\'s limits. A block is kept until '
          + 'you unblock the person in the editor or either account is '
          + 'deleted. You can turn feedback off for each resume in the '
          + 'publish settings. If an owner reports feedback to us as a '
          + 'serious breach '
          + 'of the Terms of Service, we read that feedback, and look at the '
          + 'sender\'s account ID and resume addresses, to check the report.',
          'When you delete your account:',
        ],
        items: [
          'Access is removed immediately.',
          'Uploaded photos are deleted, normally within 24 hours.',
          'Database backups keep earlier copies for up to about 5 weeks '
          + 'after that (a 30-day recovery window plus the weekly full '
          + 'backup it needs); they are used only for disaster recovery.',
          'Records of account deletions and provider unlinks, holding only '
          + 'the event type and time, are kept for 180 days, then removed by '
          + 'the daily cleanup.',
          'When we check or delete an account over a breach of our Terms of '
          + 'Service, we keep a record of the account ID, the web addresses of '
          + 'its resumes, the ID of the reported feedback (if any), and the '
          + 'time, for up to 180 days.',
        ],
      },
      {
        heading: 'Emails',
        paragraphs: [
          'We send only account emails: email verification, password '
          + 'reset, and security notices when your password, second '
          + 'factor, passkeys, authenticator app, or recovery codes '
          + 'change. No marketing.',
        ],
      },
      {
        heading: 'Your rights',
        paragraphs: [
          'You have the right to know how your personal data is processed; to '
          + 'consent, refuse, or withdraw consent; to view, correct, or ask us '
          + 'to correct it; to ask for a copy, deletion, or restricted '
          + 'processing, and to object to processing; to ask us or the '
          + 'competent authorities to take measures to protect your data; and '
          + 'to complain, report, sue, and claim damages as the law allows. '
          + 'You can edit or delete your resumes, projects, tracks, and '
          + 'feedback yourself on their own pages, and export your data or '
          + 'delete your account in Settings. Send other requests to the '
          + 'address below; if a request concerns an account, send it from '
          + 'that account\'s email address so we can verify it. We reply '
          + 'within 2 working days. We let you view, correct, or get a copy of '
          + 'your data within 10 days; delete data within 20 days; and handle '
          + 'requests to restrict, object, withdraw consent, or take '
          + 'protective measures within 15 days. If a request needs more time, '
          + 'we tell you why and extend only once, within the limits the law '
          + 'allows.',
          'If an incident exposes or loses your personal data, we report '
          + 'it to the data protection authority of the Ministry of '
          + 'Public Security as the law requires, and we email you.',
        ],
      },
      {
        heading: 'Changes and contact',
        paragraphs: [
          'When this policy changes, we update this page and its date. '
          + 'If we change why we process data or what we collect, we '
          + 'will email you before the change applies.',
        ],
        contactLabel: 'Send questions and requests to',
      },
    ],
  },
  terms: {
    title: 'Terms of Service',
    description:
      'The terms for using aboutme.vn, a free and open-source resume '
      + 'builder.',
    intro: 'These terms apply when you use aboutme.vn.',
    sections: [
      {
        heading: 'The service',
        paragraphs: [
          'aboutme.vn is free. Its code is open source under the '
          + 'AGPL-3.0 license.',
        ],
        repositoryLink: 'Source code on GitHub',
      },
      {
        heading: 'Your content',
        paragraphs: [
          'You own the content you create. You give aboutme.vn permission '
          + 'to store, back up, render as PDF, send to AI assistants you '
          + 'connect, and display your content the way you choose, for '
          + 'example by publishing a resume. This permission ends when '
          + 'you delete the content, except for earlier versions in a '
          + 'resume\'s history until they are 30 days old or you delete that '
          + 'history, and backup copies until they expire.',
          'If you turn on Show in the community showcase for a resume, '
          + 'you also let aboutme.vn show its preview image, template, '
          + 'language, and the role you picked on the showcase page, '
          + 'until you turn it off or unpublish.',
          'When you send feedback on someone\'s resume, you let aboutme.vn '
          + 'store it and show it to that resume\'s owner, together with the '
          + 'name you typed, until one of you deletes it or it expires. The '
          + 'owner may delete it or block you without giving a reason. '
          + 'Feedback is its writer\'s opinion, not aboutme.vn\'s.',
          'You are responsible for what you publish, including its '
          + 'accuracy and your right to share other people\'s '
          + 'information or images.',
        ],
      },
      {
        heading: 'Acceptable use',
        paragraphs: [
          'Do not use aboutme.vn to:',
        ],
        items: [
          'post illegal content;',
          'impersonate anyone;',
          'post other people\'s personal data without their permission;',
          'threaten, harass or insult people in feedback on their resumes;',
          'send spam, spread malware, or abuse the service or other people.',
        ],
        after: [
          'We may remove content or delete accounts that break these rules.',
        ],
      },
      {
        heading: 'Your account',
        items: [
          'Keep your password safe.',
          'One person per account.',
          'Up to three resumes per account.',
          'You must be at least 16 years old.',
          'If we learn an account belongs to someone under 16, we will '
          + 'delete it.',
          'You are responsible for what an AI assistant you connect does '
          + 'with your account.',
        ],
      },
      {
        heading: 'Termination',
        paragraphs: [
          'You can delete your account at any time. If we remove content '
          + 'or suspend an account for a breach, we will email you and '
          + 'allow reasonable time to export your data, unless the '
          + 'breach is serious or the law requires otherwise.',
        ],
      },
      {
        heading: 'No warranty',
        paragraphs: [
          'The service is provided as is. It may change and may '
          + 'occasionally be unavailable. If we plan to shut it down, we '
          + 'will try to give notice first so you can export your data.',
        ],
      },
      {
        heading: 'Limitation of liability',
        paragraphs: [
          'Our liability is limited to the extent the law allows.',
        ],
      },
      {
        heading: 'Credits',
        paragraphs: [
          'The LinkedIn icon is from Font Awesome Free by Fonticons, Inc., '
          + 'licensed under CC BY 4.0 (creativecommons.org/licenses/by/4.0). '
          + 'The GitHub and X icons are from Simple Icons (CC0). Fonts are '
          + 'licensed under the SIL Open Font License; the full notices are '
          + 'in the source code. Trademarks belong to their owners.',
        ],
      },
      {
        heading: 'Governing law',
        paragraphs: [
          'These terms are governed by the laws of Vietnam.',
          'If a dispute arises, we will first try to resolve it by '
          + 'negotiation; if that fails, it will be resolved under '
          + 'Vietnamese law.',
        ],
      },
      {
        heading: 'Changes and contact',
        paragraphs: [
          'When these terms change, we update this page and its date. If '
          + 'a change is material, we will email you at least 15 days '
          + 'before it applies. If you do not agree, you can export your '
          + 'data and delete your account before that date. If you keep '
          + 'using the service after a change takes effect, you accept '
          + 'the updated terms. If a change needs your consent under the '
          + 'law, we will ask for it separately; continued use does not '
          + 'count as consent.',
        ],
        contactLabel: 'Contact',
      },
    ],
  },
};
