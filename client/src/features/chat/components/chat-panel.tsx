"use client";

import * as React from "react";
import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerProvider,
  MessageScrollerViewport,
} from "@/components/ui/message-scroller";
import { ChatMessageItem } from "./chat-message-item";
import { ChatInputForm } from "./chat-input-form";
import { DaySeparator } from "./day-separator";
import { useChannelMessages } from "../queries/use-channel-messages";
import { mapMessage } from "../utils/message-mapper";
import { useSendMessage } from "../queries/use-send-message";
import { useChannelSocket } from "../hooks/use-channel-socket";

export default function ChatPanel({ channelId }: { channelId: string }) {
  const messagesEndRef = React.useRef<HTMLDivElement>(null);

  const { data, isLoading, isError } = useChannelMessages(channelId);

  const { mutateAsync: sendMessage, isPending: isSending } =
    useSendMessage(channelId);

  useChannelSocket(channelId, !!data);

  const messages = React.useMemo(
    () => data?.data.messages.map(mapMessage) ?? [],
    [data],
  );

  const handleSendMessage = async (content: string) => {
    await sendMessage({ content });
  };

  React.useEffect(() => {
    messagesEndRef.current?.scrollIntoView({
      behavior: "smooth",
    });
  }, [messages]);

  if (isLoading) {
    return <div>Loading messages...</div>;
  }

  if (isError) {
    return <div>Failed to load messages.</div>;
  }
  return (
    <div className="flex flex-1 min-h-0 flex-col overflow-hidden bg-background text-foreground">
      <MessageScrollerProvider autoScroll>
        <MessageScroller className="flex-1 min-h-0">
          <MessageScrollerViewport className="p-6">
            <div className="flex flex-col">
              <DaySeparator label="Today" />

              <MessageScrollerContent className="space-y-2">
                {messages.map((msg) => (
                  <ChatMessageItem key={msg.id} message={msg} />
                ))}
                <div ref={messagesEndRef} />
              </MessageScrollerContent>
            </div>
          </MessageScrollerViewport>

          <MessageScrollerButton />
        </MessageScroller>
      </MessageScrollerProvider>

      <ChatInputForm onSendMessage={handleSendMessage} isSending={isSending} />
    </div>
  );
}
