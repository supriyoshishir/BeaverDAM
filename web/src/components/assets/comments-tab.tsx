"use client";

import * as React from "react";
import { Loader2, MessageSquare, Trash2 } from "lucide-react";

import { Avatar } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Textarea } from "@/components/ui/textarea";
import { Markdown } from "@/components/assets/markdown";
import { formatRelativeTime, initials } from "@/lib/format";
import { useUser } from "@/lib/auth";
import {
  useAssetComments,
  useDeleteComment,
  usePostComment,
} from "@/hooks/use-asset";
import type { Comment } from "@/types";

export function CommentsTab({
  assetId,
  isExternal,
}: {
  assetId: string;
  isExternal: boolean;
}) {
  const comments = useAssetComments(assetId);
  const post = usePostComment(assetId);
  const [body, setBody] = React.useState("");
  const [internal, setInternal] = React.useState(!isExternal);
  const [replyTo, setReplyTo] = React.useState<string | null>(null);

  function submit(parentId?: string) {
    const text = body.trim();
    if (!text) return;
    post.mutate(
      { body: text, parentId, isInternal: isExternal ? false : internal },
      {
        onSuccess: () => {
          setBody("");
          setReplyTo(null);
        },
      },
    );
  }

  return (
    <div className="flex flex-col gap-4">
      {/* New comment */}
      <div className="flex flex-col gap-2">
        <Textarea
          value={replyTo ? "" : body}
          onChange={(e) => setBody(e.target.value)}
          placeholder="Add a comment… (supports **markdown**)"
          disabled={!!replyTo}
        />
        <div className="flex items-center justify-between">
          {!isExternal ? (
            <label className="flex items-center gap-2 text-xs text-muted-foreground">
              <Checkbox checked={internal} onCheckedChange={setInternal} />
              Internal only (hidden from external users)
            </label>
          ) : (
            <span />
          )}
          <Button
            size="sm"
            disabled={post.isPending || !body.trim() || !!replyTo}
            onClick={() => submit()}
          >
            {post.isPending && <Loader2 className="size-4 animate-spin" />}
            Comment
          </Button>
        </div>
      </div>

      {/* Thread */}
      {comments.isLoading ? (
        <div className="flex justify-center py-6">
          <Loader2 className="size-5 animate-spin text-muted-foreground" />
        </div>
      ) : !comments.data || comments.data.length === 0 ? (
        <div className="flex flex-col items-center gap-2 py-8 text-center text-sm text-muted-foreground">
          <MessageSquare className="size-6" />
          No comments yet.
        </div>
      ) : (
        <ul className="flex flex-col gap-4">
          {comments.data.map((c) => (
            <CommentItem
              key={c.id}
              assetId={assetId}
              comment={c}
              replyTo={replyTo}
              setReplyTo={setReplyTo}
            />
          ))}
        </ul>
      )}
    </div>
  );
}

function CommentItem({
  assetId,
  comment,
  replyTo,
  setReplyTo,
  depth = 0,
}: {
  assetId: string;
  comment: Comment;
  replyTo: string | null;
  setReplyTo: (id: string | null) => void;
  depth?: number;
}) {
  const user = useUser();
  const del = useDeleteComment(assetId);
  const post = usePostComment(assetId);
  const [reply, setReply] = React.useState("");
  const isOwn = user?.id === comment.userId;

  return (
    <li className={depth > 0 ? "ml-8" : ""}>
      <div className="flex gap-3">
        <Avatar fallback={initials(comment.userId.slice(0, 2) || "U")} className="size-7" />
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <span className="text-sm font-medium">
              {isOwn ? "You" : `User ${comment.userId.slice(0, 6)}`}
            </span>
            <span className="text-xs text-muted-foreground">
              {formatRelativeTime(comment.createdAt)}
            </span>
            {comment.isInternal && (
              <span className="rounded bg-amber-500/10 px-1.5 py-0.5 text-[10px] text-amber-700 dark:text-amber-400">
                Internal
              </span>
            )}
          </div>
          <Markdown>{comment.body}</Markdown>
          <div className="mt-1 flex items-center gap-3">
            <button
              onClick={() => setReplyTo(replyTo === comment.id ? null : comment.id)}
              className="text-xs text-muted-foreground hover:text-foreground"
            >
              Reply
            </button>
            {isOwn && (
              <button
                onClick={() => del.mutate(comment.id)}
                className="flex items-center gap-1 text-xs text-muted-foreground hover:text-destructive"
              >
                <Trash2 className="size-3" /> Delete
              </button>
            )}
          </div>

          {replyTo === comment.id && (
            <div className="mt-2 flex flex-col gap-2">
              <Textarea
                value={reply}
                onChange={(e) => setReply(e.target.value)}
                placeholder="Write a reply…"
                className="min-h-12"
              />
              <div className="flex justify-end gap-2">
                <Button size="sm" variant="ghost" onClick={() => setReplyTo(null)}>
                  Cancel
                </Button>
                <Button
                  size="sm"
                  disabled={!reply.trim() || post.isPending}
                  onClick={() =>
                    post.mutate(
                      { body: reply.trim(), parentId: comment.id, isInternal: comment.isInternal },
                      { onSuccess: () => { setReply(""); setReplyTo(null); } },
                    )
                  }
                >
                  Reply
                </Button>
              </div>
            </div>
          )}
        </div>
      </div>

      {comment.replies && comment.replies.length > 0 && (
        <ul className="mt-3 flex flex-col gap-3">
          {comment.replies.map((r) => (
            <CommentItem
              key={r.id}
              assetId={assetId}
              comment={r}
              replyTo={replyTo}
              setReplyTo={setReplyTo}
              depth={depth + 1}
            />
          ))}
        </ul>
      )}
    </li>
  );
}
