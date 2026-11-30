"use client";

import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import { formatMemberNumber, isAllFours, parseMemberNumber } from "@/lib/member-qr";

export type NumberTarget = { id: string; name: string; memberNumber: string };

// Superadmin only (the backend enforces it). Pass null to close.
export function MemberNumberDialog({
  member,
  onClose,
  onSaved,
}: {
  member: NumberTarget | null;
  onClose: () => void;
  onSaved: () => unknown;
}) {
  return (
    <Dialog open={member !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-sm">
        {member && <NumberForm key={member.id} member={member} onClose={onClose} onSaved={onSaved} />}
      </DialogContent>
    </Dialog>
  );
}

function NumberForm({
  member,
  onClose,
  onSaved,
}: {
  member: NumberTarget;
  onClose: () => void;
  onSaved: () => unknown;
}) {
  const [text, setText] = useState(formatMemberNumber(member.memberNumber));
  const [saving, setSaving] = useState(false);
  // The server's answer (e.g. number already in use), cleared on the next edit.
  const [rejected, setRejected] = useState("");

  const number = parseMemberNumber(text);
  const problem =
    rejected ||
    (text.trim() === ""
      ? ""
      : !number
        ? "Digits only, 1 to 999999999."
        : isAllFours(number)
          ? "Numbers made only of 4s are not used."
          : "");
  const changed = !!number && number !== member.memberNumber;

  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!number || problem || !changed) return;
    setSaving(true);
    try {
      await api.setMemberNumber(member.id, number);
    } catch (err) {
      const message = err instanceof Error ? err.message : "Couldn't change the number";
      setRejected(
        /already in use/i.test(message)
          ? `${formatMemberNumber(number)} already belongs to another member.`
          : message
      );
      setSaving(false);
      return;
    }
    toast.success(`Member number is now ${formatMemberNumber(number)}`);
    onClose();
    await onSaved();
  };

  return (
    <form onSubmit={save} className="flex flex-col gap-4">
      <DialogTitle className="pr-8">Edit member number</DialogTitle>
      <DialogDescription className="break-words">
        {member.name}
        <br />
        Currently {formatMemberNumber(member.memberNumber)}.
      </DialogDescription>

      <div className="flex flex-col gap-1.5">
        <Label htmlFor="memberNumber">New number</Label>
        <Input
          id="memberNumber"
          inputMode="numeric"
          autoComplete="off"
          maxLength={14}
          value={text}
          aria-invalid={!!problem}
          aria-describedby="memberNumber-help"
          onChange={(e) => {
            setText(e.target.value);
            setRejected("");
          }}
        />
        <p
          id="memberNumber-help"
          role={problem ? "alert" : undefined}
          className={problem ? "text-sm text-destructive" : "text-xs text-muted-foreground"}
        >
          {problem || "The QR code still works. The member should download their card again."}
        </p>
      </div>

      <DialogFooter>
        <Button type="button" variant="outline" disabled={saving} onClick={onClose}>
          Cancel
        </Button>
        <Button type="submit" disabled={saving || !changed || !!problem}>
          {saving ? "Saving…" : "Confirm"}
        </Button>
      </DialogFooter>
    </form>
  );
}
