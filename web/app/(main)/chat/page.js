import { Suspense } from "react";
import ChatScreen from "./ChatScreen";

export default function ChatPage() {
  return (
    <Suspense fallback={<p>Loading…</p>}>
      <ChatScreen />
    </Suspense>
  );
}
