const MESSAGES = [
  { id: 1, friendUsername: "ana", authorUsername: "ana", text: "Hey! Did you see the new wireframes?", sentAt: "2026-12-03T22:10:00Z" },
  { id: 2, friendUsername: "ana", authorUsername: "jose", text: "Yes! I'm coding them right now", sentAt: "2026-12-03T22:12:00Z" },
  { id: 3, friendUsername: "ana", authorUsername: "ana", text: "Nice", sentAt: "2026-12-04T17:01:00Z" },
  { id: 4, friendUsername: "ana", authorUsername: "ana", text: "Send me a screenshot when the chat is ready. I want to see how a long message looks when it needs more than one line.", sentAt: "2026-12-04T17:02:00Z" },
  { id: 5, friendUsername: "ana", authorUsername: "jose", text: "Almost there", sentAt: "2026-12-04T17:30:00Z" },
  { id: 6, friendUsername: "luis", authorUsername: "luis", text: "Lunch?", sentAt: "2026-12-04T18:00:00Z" },
];

export function getMessagesWith(friendUsername) {
  return MESSAGES.filter((message) => message.friendUsername === friendUsername);
}
