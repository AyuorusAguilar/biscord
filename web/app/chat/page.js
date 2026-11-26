import { Suspense } from 'react';
import Conversation from './Conversation';

export default function ChatPage() {
  return (
    <Suspense fallback={<p>Loading…</p>}>
      <Conversation />
    </Suspense>
  );
}