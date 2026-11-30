"use client";

import { useState } from "react";
import { TriangleAlert } from "lucide-react";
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
import { formatDate, renewedUntil, todayISO } from "@/lib/dash-utils";

export type MembershipTarget = {
  id: string;
  /** Name or email, so the admin can see whose membership is changing. */
  name: string;
  /** Current last valid day, YYYY-MM-DD. */
  expiry: string | null;
};

// Every membership change goes through this: it shows the old and new date and
// saves only on confirm. Pass null to close.
export function MembershipDialog({
  member,
  onClose,
  onSaved,
}: {
  member: MembershipTarget | null;
  onClose: () => void;
  onSaved: () => unknown;
}) {
  return (
    <Dialog open={member !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="sm:max-w-sm">
        {member && <MembershipForm key={member.id} member={member} onClose={onClose} onSaved={onSaved} />}
      </DialogContent>
    </Dialog>
  );
}

function MembershipForm({
  member,
  onClose,
  onSaved,
}: {
  member: MembershipTarget;
  onClose: () => void;
  onSaved: () => unknown;
}) {
  const renewed = renewedUntil(member.expiry);
  const [date, setDate] = useState(renewed);
  const [saving, setSaving] = useState(false);
  const ends = date !== "" && date < todayISO();

  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      await api.setMembershipExpiry(member.id, date);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Couldn't update the membership");
      setSaving(false);
      return;
    }
    toast.success(`Membership valid until ${formatDate(date)}`);
    onClose();
    await onSaved();
  };

  return (
    <form onSubmit={save} className="flex flex-col gap-4">
      <DialogTitle className="pr-8">Edit membership</DialogTitle>
      <DialogDescription className="break-words">
        {member.name}
        <br />
        {member.expiry ? `Currently valid until ${formatDate(member.expiry)}.` : "No expiry date yet."}
      </DialogDescription>

      <div className="flex flex-col gap-1.5">
        <Label htmlFor="expiresOn">Valid until</Label>
        <div className="flex gap-2">
          <Input
            id="expiresOn"
            type="date"
            required
            min="2000-01-01"
            max="2100-12-31"
            value={date}
            onChange={(e) => setDate(e.target.value)}
          />
          <Button type="button" variant="outline" onClick={() => setDate(renewed)}>
            +3 years
          </Button>
        </div>
        <p className="text-xs text-muted-foreground">Pick any date, earlier ones too.</p>
      </div>

      {ends && (
        <p role="alert" className="flex gap-2 text-sm text-destructive">
          <TriangleAlert className="mt-0.5 size-4 shrink-0" />
          This date has passed: the member will show as Expired.
        </p>
      )}

      <DialogFooter>
        <Button type="button" variant="outline" disabled={saving} onClick={onClose}>
          Cancel
        </Button>
        <Button type="submit" disabled={saving || !date || date === member.expiry}>
          {saving ? "Saving…" : "Confirm"}
        </Button>
      </DialogFooter>
    </form>
  );
}
