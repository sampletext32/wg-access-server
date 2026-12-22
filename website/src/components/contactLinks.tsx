import React from 'react';
import Link from '@mui/material/Link';

// Where to find the people the server names in its refusal. The key is the
// stem of the name, as the sentence uses it in another case ("Обратитесь к
// Алексею или Егору" - Алексею has no "й").
const contacts: [stem: string, url: string][] = [
  ['Алексе', 'https://vk.com/itpark32_official'],
  ['Егор', 'https://t.me/bird_egop'],
];

// the stem and the rest of its word, so "Егору" is one link, not "Егор"+"у"
const named = new RegExp('((?:' + contacts.map(([stem]) => stem).join('|') + ')[а-яё]*)');

// contactLinks turns the names in a server message into links, and drops the
// gRPC code in front of it ("[permission_denied] …"). The text is the
// server's; only the names become clickable. Undefined when the message names
// nobody, so the caller shows it as it is.
export function contactLinks(message: string): React.ReactNode | undefined {
  const text = message.replace(/^\[[a-z_]+\]\s*/, '');
  if (!named.test(text)) {
    return undefined;
  }
  return text.split(named).map((part, i) => {
    const contact = contacts.find(([stem]) => part.startsWith(stem));
    return contact ? (
      <Link key={i} href={contact[1]} target="_blank" rel="noopener">
        {part}
      </Link>
    ) : (
      part
    );
  });
}
