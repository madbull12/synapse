import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import {
  AtSign,
  Paperclip,
  SendHorizontal,
  Smile,
  Sparkles,
} from "lucide-react";
import React from "react";

interface ChatInputFormProps {
  onSendMessage: (content: string) => Promise<void>;
  isSending: boolean;
  placeholder?: string;
}

export function ChatInputForm({
  onSendMessage,
  isSending,
  placeholder = "Message #product-design",
}: ChatInputFormProps) {
  const [inputValue, setInputValue] = React.useState("");
  const [failed, setFailed] = React.useState(false);
  const submitting = React.useRef(false);

  const handleSubmit = async (e?: React.FormEvent) => {
    e?.preventDefault();

    const content = inputValue.trim();

    if (!content || isSending || submitting.current) return;

    submitting.current = true;
    setFailed(false);

    try {
      await onSendMessage(content);
      setInputValue("");
    } catch {
      setFailed(true);
    } finally {
      submitting.current = false;
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault();
      void handleSubmit();
    }
  };

  return (
    <div className="shrink-0 border-t border-border bg-background px-6 py-4">
      <form
        onSubmit={handleSubmit}
        className="border rounded-xl bg-muted/20 focus-within:ring-1 focus-within:ring-ring transition-all p-2 flex flex-col gap-2"
      >
        <Textarea
          value={inputValue}
          onChange={(e) => setInputValue(e.target.value)}
          onKeyDown={handleKeyDown}
          readOnly={isSending}
          placeholder={placeholder}
          className="w-full bg-transparent resize-none outline-none px-3 py-2 text-sm max-h-32"
          rows={1}
        />
        <div className="flex items-center justify-between px-1">
          <div className="flex items-center gap-1">
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="size-8 text-muted-foreground hover:text-foreground"
            >
              <Paperclip className="size-4" />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="size-8 text-muted-foreground hover:text-foreground"
            >
              <AtSign className="size-4" />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="size-8 text-muted-foreground hover:text-foreground"
            >
              <Smile className="size-4" />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="size-8 text-muted-foreground hover:text-foreground"
            >
              <Sparkles className="size-4" />
            </Button>
          </div>
          <Button
            loading={isSending}
            type="submit"
            size="icon"
            className="size-8 rounded-lg shrink-0"
            disabled={!inputValue.trim()}
          >
            <SendHorizontal className="size-4" />
          </Button>
        </div>
      </form>
      {failed && (
        <p role="alert" className="mt-2 text-sm text-destructive">
          Couldn’t confirm delivery. Check the chat before retrying.
        </p>
      )}
    </div>
  );
}
