'use client';
import { useSearchParams } from 'next/navigation';

export default function Conversation() {
  const friend = useSearchParams().get('u');
  return <h1>Chat with {friend}</h1>;
}