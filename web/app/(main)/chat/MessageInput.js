import { useState } from "react";
import Button from "@/app/_components/Button";
import styles from "./MessageInput.module.css";

export default function MessageInput({ friendName, onSend }) {
  const [text, setText] = useState("");
  const trimmedText = text.trim();
  const canSend = trimmedText.length > 0;

  function handleSubmit(event) {
    event.preventDefault();
    if (!canSend) {
      return;
    }
    onSend(trimmedText);
    setText("");
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      <input
        className={styles.input}
        value={text}
        onChange={(event) => setText(event.target.value)}
        placeholder={`Write to ${friendName}…`}
        aria-label={`Message ${friendName}`}
      />
      <Button type="submit" isDisabled={!canSend}>
        Send
      </Button>
    </form>
  );
}
