import React from 'react';
import Link from '@mui/material/Link';

// Where to find the people the server names in its refusal, keyed by the form
// the sentence uses ("Обратитесь к Алексею или Егору").
const contacts: Record<string, string> = {
  Алексей: 'https://vk.com/itpark32_official',
  Егор: 'https://t.me/bird_egop',
};

const named = new RegExp('(' + Object.keys(contacts).join('|') + ')');

// contactLinks turns the names in a server message into links, and drops the
// gRPC code in front of it ("[permission_denied] …"). The text is the
// server's; only the names become clickable. Undefined when the message names
// nobody, so the caller shows it as it is.
export function contactLinks(message: string): React.ReactNode | undefined {
  const text = message.replace(/^\[[a-z_]+\]\s*/, '');
  if (!named.test(text)) {
    return undefined;
  }
  return text.split(named).map((part, i) =>
    contacts[part] ? (
      <Link key={i} href={contacts[part]} target="_blank" rel="noopener">
        {part}
      </Link>
    ) : (
      part
    ),
  );
}
