import { useEffect, useRef } from "react";
import {
  formatDay,
  groupConsecutiveByAuthor,
  groupMessagesByDay,
} from "@/app/_lib/messages";
import DateDivider from "./DateDivider";
import MessageGroup from "./MessageGroup";
import styles from "./MessageList.module.css";

export default function MessageList({ messages, currentUser, friend }) {
  const listRef = useRef(null);

  useEffect(() => {
    const list = listRef.current;
    list.scrollTop = list.scrollHeight;
  }, [messages]);

  const hasMessages = messages.length > 0;
  const days = groupMessagesByDay(messages);

  return (
    <div ref={listRef} className={styles.list}>
      {!hasMessages && <p className={styles.empty}>Say hi to {friend.name}!</p>}
      {days.map((day) => (
        <section key={day.key} className={styles.day}>
          <DateDivider label={formatDay(day.messages[0].sentAt)} />
          {groupConsecutiveByAuthor(day.messages).map((group) => {
            const isMine = group.authorUsername === currentUser.username;

            return (
              <MessageGroup
                key={group.id}
                authorName={isMine ? currentUser.name : friend.name}
                isMine={isMine}
                sentAt={group.sentAt}
                messages={group.messages}
              />
            );
          })}
        </section>
      ))}
    </div>
  );
}
