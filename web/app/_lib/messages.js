export function groupMessagesByDay(messages) {
  const days = [];

  for (const message of messages) {
    const dayKey = new Date(message.sentAt).toDateString();
    const lastDay = days.at(-1);

    if (lastDay?.key === dayKey) {
      lastDay.messages.push(message);
    } else {
      days.push({ key: dayKey, messages: [message] });
    }
  }

  return days;
}

export function groupConsecutiveByAuthor(messages) {
  const groups = [];

  for (const message of messages) {
    const lastGroup = groups.at(-1);

    if (lastGroup?.authorUsername === message.authorUsername) {
      lastGroup.messages.push(message);
    } else {
      groups.push({
        id: message.id,
        authorUsername: message.authorUsername,
        sentAt: message.sentAt,
        messages: [message],
      });
    }
  }

  return groups;
}

export function formatDay(isoDate) {
  return new Date(isoDate).toLocaleDateString("en-US", { month: "long", day: "numeric" });
}

export function formatTime(isoDate) {
  return new Date(isoDate).toLocaleTimeString("en-US", { hour: "numeric", minute: "2-digit" });
}
