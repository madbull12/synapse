export interface CodeBlock {
  filename: string;
  code: string;
}

export interface Message {
  id: string;
  sender: string;
  avatar: string;
  time: string;
  content: string;
  isAI: boolean;
  codeBlock?: CodeBlock;
}
