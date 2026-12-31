export const messageKeys = {
  channel: (channelId: string) => ["messages", channelId] as const,
};
