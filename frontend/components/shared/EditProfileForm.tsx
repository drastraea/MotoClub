"use client";

import { useCallback, useState } from "react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { ImageDropzone } from "@/components/shared/ImageDropzone";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { api, type Profile } from "@/lib/api";
import { useAuth } from "@/hooks/useAuth";
import { useApiData } from "@/hooks/useApiData";
import { getSession, setSession } from "@/lib/session";

const bloodTypes = ["A", "B", "AB", "O"] as const;

const editProfileSchema = z.object({
  name: z.string().min(2, "Name is too short"),
  phoneNumber: z.string().min(8, "Enter a valid phone number"),
  placeOfBirth: z.string().min(2, "Required"),
  dateOfBirth: z.string().min(1, "Required"),
  address: z.string().min(5, "Required"),
  instagramUsername: z.string().optional(),
  bloodType: z.string().min(1, "Required"),
  emergencyContactName: z.string().min(2, "Required"),
  emergencyContactPhoneNumber: z.string().min(8, "Enter a valid phone number"),
  motorbikeName: z.string().min(2, "Required"),
  motorbikeBrand: z.string().min(2, "Required"),
  motorbikeType: z.string().min(1, "Required"),
  plateNumber: z.string().min(3, "Required"),
});

type EditProfileValues = z.infer<typeof editProfileSchema>;

function toDefaults(p: Profile): EditProfileValues {
  return {
    name: p.name,
    phoneNumber: p.phoneNumber,
    placeOfBirth: p.placeOfBirth,
    dateOfBirth: p.dateofBirth,
    address: p.address,
    instagramUsername: p.instagramUsername,
    bloodType: p.bloodType,
    emergencyContactName: p.emergencyContactName,
    emergencyContactPhoneNumber: p.emergencyContactPhoneNumber,
    motorbikeName: p.motorbikeName,
    motorbikeBrand: p.motorbikeBrand,
    motorbikeType: p.motorbikeType,
    plateNumber: p.plateNumber,
  };
}

// Edits the signed-in member's own details, or (for admins) those of `memberId`.
export function EditProfileForm({
  memberId: target,
  backHref = "/dashboard/profile",
}: {
  memberId?: string;
  backHref?: string;
}) {
  const { user } = useAuth();
  const memberId = target ?? user?.id;

  const { data: profile, loading, error } = useApiData(
    useCallback(() => {
      if (!memberId) return Promise.reject(new Error("Not signed in"));
      return api.getProfile(memberId);
    }, [memberId]),
    [memberId]
  );

  if (loading) return <p className="text-sm text-muted-foreground">Loading…</p>;
  if (error || !profile || !memberId) {
    return <p className="text-sm text-destructive">{error ?? "Profile not found."}</p>;
  }

  return <InnerForm memberId={memberId} profile={profile} backHref={backHref} />;
}

function InnerForm({
  memberId,
  profile,
  backHref,
}: {
  memberId: string;
  profile: Profile;
  backHref: string;
}) {
  const router = useRouter();
  const defaults = toDefaults(profile);
  const [selfie, setSelfie] = useState(profile.motorbikeSelfieLinkPath);
  const [rider, setRider] = useState(profile.riderPhotoLinkPath);
  // Keeps a blood type saved earlier selectable even if it is not in the list.
  const bloodOptions: string[] = [...new Set([...bloodTypes, profile.bloodType].filter(Boolean))];
  const {
    register,
    handleSubmit,
    setValue,
    formState: { errors, isSubmitting },
  } = useForm<EditProfileValues>({
    resolver: zodResolver(editProfileSchema),
    defaultValues: defaults,
  });

  const onSubmit = async ({ dateOfBirth, instagramUsername, plateNumber, ...values }: EditProfileValues) => {
    try {
      await api.updateProfile(memberId, {
        ...values,
        dateofBirth: dateOfBirth,
        instagramUsername: instagramUsername ?? "",
        plateNumber: plateNumber.trim().toUpperCase(),
        motorbikeSelfieLinkPath: selfie !== profile.motorbikeSelfieLinkPath ? selfie : undefined,
        riderPhotoLinkPath: rider !== profile.riderPhotoLinkPath ? rider : undefined,
      });
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Save failed");
      return;
    }
    // The header shows the signed-in name.
    const session = getSession();
    if (session?.id === memberId) setSession({ ...session, name: values.name.trim() });
    toast.success("Saved");
    router.push(backHref);
  };

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="flex flex-col gap-6">
      <Card>
        <CardHeader>
          <CardTitle className="text-xs tracking-widest uppercase">Personal Information</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="name">Full Name</Label>
              <Input id="name" aria-invalid={!!errors.name} {...register("name")} />
              {errors.name && <p className="text-sm text-destructive">{errors.name.message}</p>}
            </div>

            <div className="flex flex-col gap-1.5">
              <Label htmlFor="email">Email</Label>
              <Input id="email" type="email" value={profile.email} disabled readOnly />
              <p className="text-xs text-muted-foreground">Tied to Google sign-in, so it can&apos;t be changed.</p>
            </div>

            <div className="flex flex-col gap-1.5">
              <Label htmlFor="phoneNumber">Phone Number</Label>
              <Input id="phoneNumber" type="tel" aria-invalid={!!errors.phoneNumber} {...register("phoneNumber")} />
              {errors.phoneNumber && <p className="text-sm text-destructive">{errors.phoneNumber.message}</p>}
            </div>

            <div className="flex flex-col gap-1.5">
              <Label htmlFor="instagramUsername">Instagram Username</Label>
              <Input id="instagramUsername" {...register("instagramUsername")} />
            </div>

            <div className="flex flex-col gap-1.5">
              <Label htmlFor="placeOfBirth">Place of Birth</Label>
              <Input id="placeOfBirth" aria-invalid={!!errors.placeOfBirth} {...register("placeOfBirth")} />
              {errors.placeOfBirth && <p className="text-sm text-destructive">{errors.placeOfBirth.message}</p>}
            </div>

            <div className="flex flex-col gap-1.5">
              <Label htmlFor="dateOfBirth">Date of Birth</Label>
              <Input id="dateOfBirth" type="date" aria-invalid={!!errors.dateOfBirth} {...register("dateOfBirth")} />
              {errors.dateOfBirth && <p className="text-sm text-destructive">{errors.dateOfBirth.message}</p>}
            </div>

            <div className="flex flex-col gap-1.5">
              <Label htmlFor="bloodType">Blood Type</Label>
              <Select
                defaultValue={defaults.bloodType}
                onValueChange={(v) => v && setValue("bloodType", v)}
              >
                <SelectTrigger id="bloodType" className="w-full" aria-invalid={!!errors.bloodType}>
                  <SelectValue placeholder="Select blood type" />
                </SelectTrigger>
                <SelectContent>
                  {bloodOptions.map((type) => (
                    <SelectItem key={type} value={type}>
                      {type}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              {errors.bloodType && <p className="text-sm text-destructive">Required</p>}
            </div>

            <div className="flex flex-col gap-1.5 sm:col-span-2">
              <Label htmlFor="address">Address</Label>
              <Textarea id="address" rows={3} aria-invalid={!!errors.address} {...register("address")} />
              {errors.address && <p className="text-sm text-destructive">{errors.address.message}</p>}
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-xs tracking-widest uppercase">Emergency Contact</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="emergencyContactName">Emergency Contact Name</Label>
              <Input
                id="emergencyContactName"
                aria-invalid={!!errors.emergencyContactName}
                {...register("emergencyContactName")}
              />
              {errors.emergencyContactName && (
                <p className="text-sm text-destructive">{errors.emergencyContactName.message}</p>
              )}
            </div>

            <div className="flex flex-col gap-1.5">
              <Label htmlFor="emergencyContactPhoneNumber">Emergency Contact Phone</Label>
              <Input
                id="emergencyContactPhoneNumber"
                type="tel"
                aria-invalid={!!errors.emergencyContactPhoneNumber}
                {...register("emergencyContactPhoneNumber")}
              />
              {errors.emergencyContactPhoneNumber && (
                <p className="text-sm text-destructive">{errors.emergencyContactPhoneNumber.message}</p>
              )}
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-xs tracking-widest uppercase">Motorbike</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="motorbikeName">Motorbike Name</Label>
              <Input id="motorbikeName" aria-invalid={!!errors.motorbikeName} {...register("motorbikeName")} />
              {errors.motorbikeName && <p className="text-sm text-destructive">{errors.motorbikeName.message}</p>}
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="motorbikeBrand">Motorbike Brand</Label>
              <Input id="motorbikeBrand" aria-invalid={!!errors.motorbikeBrand} {...register("motorbikeBrand")} />
              {errors.motorbikeBrand && <p className="text-sm text-destructive">{errors.motorbikeBrand.message}</p>}
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="motorbikeType">Motorbike Type</Label>
              <Input id="motorbikeType" aria-invalid={!!errors.motorbikeType} {...register("motorbikeType")} />
              {errors.motorbikeType && <p className="text-sm text-destructive">{errors.motorbikeType.message}</p>}
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="plateNumber">Plate Number</Label>
              <Input
                id="plateNumber"
                className="uppercase"
                aria-invalid={!!errors.plateNumber}
                {...register("plateNumber")}
              />
              {errors.plateNumber && <p className="text-sm text-destructive">{errors.plateNumber.message}</p>}
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-xs tracking-widest uppercase">Photos</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="flex flex-col gap-1.5">
              <Label>Motorbike Selfie</Label>
              {/* Removing a new pick goes back to the saved photo. */}
              <ImageDropzone value={selfie} onChange={(url) => setSelfie(url || profile.motorbikeSelfieLinkPath)} />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label>Rider Closeup Photo</Label>
              <ImageDropzone value={rider} onChange={(url) => setRider(url || profile.riderPhotoLinkPath)} />
            </div>
          </div>
        </CardContent>
      </Card>

      <div className="sticky bottom-24 z-10 flex gap-3 rounded-xl bg-background/90 p-2 backdrop-blur lg:static lg:bg-transparent lg:p-0">
        <Button type="submit" disabled={isSubmitting}>
          {isSubmitting ? "Saving..." : "Save Changes"}
        </Button>
        <Button type="button" variant="outline" onClick={() => router.push(backHref)}>
          Cancel
        </Button>
      </div>
    </form>
  );
}
