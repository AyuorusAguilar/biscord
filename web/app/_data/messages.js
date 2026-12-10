const MESSAGES = [
  { id: 1, friendUsername: "ana", authorUsername: "ana", text: "hola que hace", sentAt: "2026-12-03T22:10:00Z" },
  { id: 2, friendUsername: "ana", authorUsername: "jose", text: "estoy cansado jefe", sentAt: "2026-12-03T22:12:00Z" },
  { id: 3, friendUsername: "ana", authorUsername: "ana", text: "ah si, que linda", sentAt: "2026-12-04T17:01:00Z" },
  { id: 4, friendUsername: "ana", authorUsername: "ana", text: "bueno, pues ha seguir trabajando", sentAt: "2026-12-04T17:02:00Z" },
  { id: 5, friendUsername: "ana", authorUsername: "jose", text: "on tas", sentAt: "2026-12-04T17:30:00Z" },
  { id: 6, friendUsername: "luis", authorUsername: "luis", text: "sisisi", sentAt: "2026-12-04T18:00:00Z" },
];

export function getMessagesWith(friendUsername) {
  return MESSAGES.filter((message) => message.friendUsername === friendUsername);
}
