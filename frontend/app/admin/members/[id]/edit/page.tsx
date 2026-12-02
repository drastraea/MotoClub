"use client";

import { useParams } from "next/navigation";
import { EditProfileForm } from "@/components/shared/EditProfileForm";

export default function EditMemberPage() {
  const { id } = useParams<{ id: string }>();

  return (
    <div>
      <h1 className="text-2xl font-semibold tracking-tight">Edit Member Data</h1>
      <div className="mt-6 max-w-2xl">
        <EditProfileForm memberId={id} backHref={`/admin/members/${id}`} />
      </div>
    </div>
  );
}
