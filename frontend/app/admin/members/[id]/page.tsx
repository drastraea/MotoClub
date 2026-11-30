"use client";

import { useCallback, useState } from "react";
import Link from "next/link";
import { useParams, useRouter, useSearchParams } from "next/navigation";
import { ArrowLeft, Check, X, CalendarPlus } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { MembershipDialog, type MembershipTarget } from "@/components/shared/MembershipDialog";
import { ProfileDetails } from "@/components/shared/ProfileDetails";
import { api } from "@/lib/api";
import { useApiData } from "@/hooks/useApiData";
import { refreshPendingCount } from "@/hooks/usePendingCount";
import { statusMeta } from "@/lib/member-status";

const PENDING = "PENDING_APPROVAL";

export default function MemberDetailPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const from = useSearchParams().get("from");
  const backHref = from === "applications" ? "/admin/members" : "/admin/users";
  const [busy, setBusy] = useState(false);
  const [renewing, setRenewing] = useState<MembershipTarget | null>(null);

  const { data: profile, loading, error, reload } = useApiData(
    useCallback(() => api.getProfile(id), [id]),
    [id]
  );

  const respond = async (action: "APPROVE" | "REJECT") => {
    setBusy(true);
    try {
      await api.setMemberStatus(id, action);
      toast.success(action === "APPROVE" ? "Application approved" : "Application rejected");
      void refreshPendingCount();
      router.push("/admin/members");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Action failed");
      setBusy(false);
    }
  };

  return (
    <div>
      <Button variant="ghost" size="sm" nativeButton={false} render={<Link href={backHref} />}>
        <ArrowLeft className="size-4" />
        Back
      </Button>

      <div className="mt-4 flex items-center justify-between">
        <h1 className="text-2xl font-semibold tracking-tight">
          {profile?.status === PENDING ? "Membership Application" : "Member Profile"}
        </h1>
        {profile && (
          <Badge variant={statusMeta(profile.status).badge}>
            {statusMeta(profile.status).label}
          </Badge>
        )}
      </div>

      {loading && !profile && <p className="mt-8 text-sm text-muted-foreground">Loading…</p>}
      {error && <p className="mt-8 text-sm text-destructive">{error}</p>}

      {profile && (
        <>
          <ProfileDetails profile={profile} memberId={id} />

          {profile.status === PENDING && (
            <div className="mt-8 flex justify-end gap-3">
              <Button variant="outline" disabled={busy} onClick={() => respond("REJECT")}>
                <X className="size-4" />
                Reject
              </Button>
              <Button disabled={busy} onClick={() => respond("APPROVE")}>
                <Check className="size-4" />
                Approve
              </Button>
            </div>
          )}

          {(profile.status === "APPROVED" || profile.status === "EXPIRED") && (
            <div className="mt-8 flex justify-end">
              <Button
                variant="outline"
                onClick={() => setRenewing({ id, name: profile.name, expiry: profile.membershipExpiresAt })}
              >
                <CalendarPlus className="size-4" />
                Edit Membership
              </Button>
            </div>
          )}
        </>
      )}

      <MembershipDialog member={renewing} onClose={() => setRenewing(null)} onSaved={reload} />
    </div>
  );
}
