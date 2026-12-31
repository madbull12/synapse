"use client";

import { useParams } from "next/navigation";
import { ChatPanel } from "@/features/chat";
import { useWorkspaceChannels } from "../hooks/queries/use-channel";
import ChannelHeader from "./channel-header";

const ChannelDashboard = () => {
  const { workspaceId, channelName } = useParams<{
    workspaceId: string;
    channelName: string;
  }>();
  const { data, isLoading, isError } = useWorkspaceChannels(workspaceId);
  const channel = data?.data.find(({ name }) => name === channelName);

  return (
    <main className="flex h-full min-h-0 flex-col overflow-hidden">
      <ChannelHeader />
      {isLoading ? (
        <div>Loading channels...</div>
      ) : isError ? (
        <div>Failed to load channels.</div>
      ) : channel ? (
        <ChatPanel key={channel.id} channelId={channel.id} />
      ) : (
        <div>Channel not found</div>
      )}
    </main>
  );
};

export default ChannelDashboard;
