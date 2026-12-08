import { useState } from "react";
import { CURRENT_USER } from "@/app/_data/currentUser";
import { getMessagesWith } from "@/app/_data/messages";
import MessageInput from "./MessageInput";
import MessageList from "./MessageList";
import styles from "./Conversation.module.css";

export default function Conversation({ friend }) {
  const [messages, setMessages] = useState(() => getMessagesWith(friend.username));

  function handleSend(text) {
    const newMessage = {
      id: Date.now(),
      friendUsername: friend.username,
      authorUsername: CURRENT_USER.username,
      text,
      sentAt: new Date().toISOString(),
    };
    setMessages((previousMessages) => [...previousMessages, newMessage]);
  }

  return (
    <main className={styles.conversation}>
      <MessageList messages={messages} currentUser={CURRENT_USER} friend={friend} />
      <MessageInput friendName={friend.name} onSend={handleSend} />
    </main>
  );
}
