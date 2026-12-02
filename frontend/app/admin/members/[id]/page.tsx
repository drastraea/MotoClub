"use client";

import { useCallback, useState } from "react";
import Link from "next/link";
import { useParams, useRouter, useSearchParams } from "next/navigation";
import { ArrowLeft, Check, X, CalendarPlus, Pencil, UserPen } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { MemberNumberDialog, type NumberTarget } from "@/components/shared/MemberNumberDialog";
import { MembershipDialog, type MembershipTarget } from "@/components/shared/MembershipDialog";
import { ProfileDetails } from "@/components/shared/ProfileDetails";
import { api } from "@/lib/api";
import { useApiData } from "@/hooks/useApiData";
import { useAuth } from "@/hooks/useAuth";
import { refreshPendingCount } from "@/hooks/usePendingCount";
import { formatMemberNumber } from "@/lib/member-qr";
import { statusMeta } from "@/lib/member-status";

const PENDING = "PENDING_APPROVAL";

export default function MemberDetailPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const from = useSearchParams().get("from");
  const backHref = from === "applications" ? "/admin/members" : "/admin/users";
  const { user } = useAuth();
  const [busy, setBusy] = useState(false);
  const [numbering, setNumbering] = useState<NumberTarget | null>(null);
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
          <div className="mt-3 flex items-center gap-3">
            <p className="text-sm text-muted-foreground">
              Member number{" "}
              <span className="font-semibold text-foreground tabular-nums">
                {profile.memberNumber ? formatMemberNumber(profile.memberNumber) : "given on approval"}
              </span>
            </p>
            {user?.role === "superadmin" && profile.memberNumber && (
              <Button
                size="sm"
                variant="outline"
                onClick={() =>
                  setNumbering({ id, name: profile.name, memberNumber: profile.memberNumber })
                }
              >
                <Pencil className="size-4" />
                Edit number
              </Button>
            )}
          </div>

          <div className="mt-3">
            <Button
              size="sm"
              variant="outline"
              nativeButton={false}
              render={<Link href={`/admin/members/${id}/edit`} />}
            >
              <UserPen className="size-4" />
              Edit member data
            </Button>
          </div>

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

      <MemberNumberDialog member={numbering} onClose={() => setNumbering(null)} onSaved={reload} />
      <MembershipDialog member={renewing} onClose={() => setRenewing(null)} onSaved={reload} />
    </div>
  );
}
