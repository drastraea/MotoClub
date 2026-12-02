// Typed client for the Brosqi.id Go backend. Every function maps 1:1 to an
// endpoint in the API contract. The JWT from the current session is attached
// automatically; the base URL comes from config (env-driven).

import { config } from "@/lib/config";
import {
  clearSession,
  decodeJwtPayload,
  getSession,
  getToken,
  setSession,
  type Role,
} from "@/lib/session";
import type { SiteContent } from "@/lib/site-content";

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

type FetchOptions = {
  method?: string;
  body?: unknown;
  auth?: boolean; // attach bearer token (default true)
  signal?: AbortSignal;
  _noRetry?: boolean; // internal: suppress the refresh-on-401 retry
};

// A single in-flight refresh shared by all concurrent 401s, so a burst of
// expired-token requests triggers exactly one POST /refresh. Resolves to the
// new access token, or null when refresh is impossible/failed (session cleared).
let refreshInFlight: Promise<string | null> | null = null;

async function refreshAccessToken(): Promise<string | null> {
  const session = getSession();
  if (!session?.refreshToken) return null;

  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      try {
        const res = await apiFetch<{ token: string; refresh_token: string }>("/refresh", {
          method: "POST",
          body: { refreshToken: session.refreshToken },
          auth: false,
          _noRetry: true,
        });
        const current = getSession();
        if (!current) return null;
        // The new token carries the member's current role.
        const role = decodeJwtPayload<{ role: Role }>(res.token)?.role ?? current.role;
        setSession({ ...current, role, token: res.token, refreshToken: res.refresh_token });
        return res.token;
      } catch {
        clearSession(); // refresh token invalid/expired/revoked — force re-login
        return null;
      } finally {
        refreshInFlight = null;
      }
    })();
  }
  return refreshInFlight;
}

async function apiFetch<T>(path: string, opts: FetchOptions = {}): Promise<T> {
  const { method = "GET", body, auth = true, signal } = opts;

  const headers: Record<string, string> = {};
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (auth) {
    const token = getToken();
    if (token) headers["Authorization"] = `Bearer ${token}`;
  }

  const res = await fetch(`${config.apiBaseUrl}${path}`, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
    signal,
  });

  // Access token expired: transparently refresh once, then retry the request.
  if (res.status === 401 && auth && !opts._noRetry && getSession()?.refreshToken) {
    const newToken = await refreshAccessToken();
    if (newToken) return apiFetch<T>(path, { ...opts, _noRetry: true });
  }

  if (res.status === 204) return undefined as T;

  const text = await res.text();
  const data = text ? JSON.parse(text) : undefined;

  if (!res.ok) {
    const message =
      (data && typeof data === "object" && "error" in data && String(data.error)) ||
      `Request failed with status ${res.status}`;
    throw new ApiError(res.status, message);
  }
  return data as T;
}

// ---- response/request shapes (mirror the Go DTOs) ----

export type GalleryItem = { id: string; link: string; is_public: boolean; created_at: string };
export type EventSummary = {
  id: string;
  title: string;
  date: string;
  time?: string; // HH:MM (WIB); empty or missing when no time is set
  image_link: string | null;
  is_public: boolean;
  last_updated_at: string;
};
export type EventDetail = {
  id: string;
  title: string;
  date: string;
  time?: string;
  location: string | null;
  description: string;
  image_link: string | null;
  is_public: boolean;
  last_updated_at: string;
};
export type Announcement = {
  id: string;
  title: string;
  description: string;
  is_public: boolean;
  last_updated_at: string;
};
export type Profile = {
  memberNumber: string; // printed on the card
  name: string;
  email: string;
  phoneNumber: string;
  placeOfBirth: string;
  dateofBirth: string;
  address: string;
  instagramUsername: string;
  bloodType: string;
  emergencyContactName: string;
  emergencyContactPhoneNumber: string;
  motorbikeName: string;
  motorbikeBrand: string;
  motorbikeType: string;
  plateNumber: string;
  motorbikeSelfieLinkPath: string;
  riderPhotoLinkPath: string;
  status: string;
  membershipExpiresAt: string | null;
  created_at: string;
  approved_at: string | null;
};
/** The details a member or admin may edit; email is tied to Google sign-in. */
export type ProfileUpdate = Pick<
  Profile,
  | "name"
  | "phoneNumber"
  | "placeOfBirth"
  | "dateofBirth"
  | "address"
  | "instagramUsername"
  | "bloodType"
  | "emergencyContactName"
  | "emergencyContactPhoneNumber"
  | "motorbikeName"
  | "motorbikeBrand"
  | "motorbikeType"
  | "plateNumber"
> & {
  /** Sent only to replace a photo. */
  motorbikeSelfieLinkPath?: string;
  riderPhotoLinkPath?: string;
};
export type Registration = {
  member_id: string;
  name: string;
  email: string;
  registered_at: string;
};
export type MemberRow = {
  id: string;
  member_number: string;
  email: string;
  role: Role;
  status: string;
  membership_expires_at: string | null;
  registration_date: string;
  approval_date: string | null;
};

export type RegisterRequest = {
  name: string;
  email: string;
  phoneNumber: string;
  placeOfBirth: string;
  dateofBirth: string;
  address: string;
  instagramUsername: string;
  bloodType: string;
  emergencyContactName: string;
  emergencyContactPhoneNumber: string;
  motorbikeName: string;
  motorbikeBrand: string;
  motorbikeType: string;
  plateNumber: string;
  motorbikeSelfieLinkPath: string;
  riderPhotoLinkPath: string;
  googleToken: string;
};

export type EventInput = {
  title: string;
  description: string;
  date: string; // YYYY-MM-DD
  time?: string; // HH:MM, optional
  location?: string | null;
  image_link?: string | null;
  is_public: boolean;
};

// ---- auth ----

export const api = {
  register: (body: RegisterRequest) =>
    apiFetch<{ id: string }>("/register", { method: "POST", body, auth: false }),

  login: (email: string, googleToken: string) =>
    apiFetch<{ id: string; token: string; refresh_token: string }>("/login", {
      method: "POST",
      body: { email, googleToken },
      auth: false,
    }),

  refresh: (refreshToken: string) =>
    apiFetch<{ token: string; refresh_token: string }>("/refresh", {
      method: "POST",
      body: { refreshToken },
      auth: false,
    }),

  logout: () =>
    apiFetch<void>("/logout", {
      method: "POST",
      body: { refreshToken: getSession()?.refreshToken ?? "" },
    }),

  // ---- landing / member area ----
  getGallery: () => apiFetch<{ contents: GalleryItem[] }>("/gallery").then((r) => r.contents),

  getEvents: (startFrom?: string) =>
    apiFetch<{ events: EventSummary[] }>(
      "/events" + (startFrom ? `?startFrom=${encodeURIComponent(startFrom)}` : "")
    ).then((r) => r.events),

  getEvent: (id: string) => apiFetch<EventDetail>(`/event/${id}`),

  getAnnouncements: (startFrom?: string) =>
    apiFetch<{ announcements: Announcement[] }>(
      "/announcements" + (startFrom ? `?startFrom=${encodeURIComponent(startFrom)}` : "")
    ).then((r) => r.announcements),

  // ---- site content (public landing page) ----
  // Backend: GET/PUT /site-content, a single jsonb row. Not implemented yet —
  // until it is, getSiteContent 404s and callers fall back to defaults.
  getSiteContent: () => apiFetch<SiteContent>("/site-content", { auth: false }),

  updateSiteContent: (body: SiteContent) =>
    apiFetch<void>("/site-content", { method: "PUT", body }),

  // ---- profile ----
  getProfile: (memberId: string) => apiFetch<Profile>(`/members/${memberId}/profile`),

  updateProfile: (memberId: string, body: ProfileUpdate) =>
    apiFetch<void>(`/members/${memberId}/profile`, { method: "PUT", body }),

  updatePhoto: (memberId: string, riderPhotoLinkPath: string) =>
    apiFetch<void>(`/members/${memberId}/photo`, { method: "PUT", body: { riderPhotoLinkPath } }),

  // ---- admin: members ----
  getRegistrationCount: () =>
    apiFetch<{ count: number }>("/members/registration/count").then((r) => r.count),

  getMemberCount: () => apiFetch<{ count: number }>("/members/count").then((r) => r.count),
  getEventCount: () => apiFetch<{ count: number }>("/events/count").then((r) => r.count),
  getAnnouncementCount: () =>
    apiFetch<{ count: number }>("/announcements/count").then((r) => r.count),

  getRegistrations: () =>
    apiFetch<{ registrations: Registration[] }>("/members/registration").then((r) => r.registrations),

  setMemberStatus: (id: string, action: "APPROVE" | "REJECT", remarks?: string) =>
    apiFetch<void>(`/members/${id}/status`, { method: "POST", body: { action, remarks: remarks ?? null } }),

  getMembers: (status?: string) =>
    apiFetch<{ members: MemberRow[] }>(
      "/members" + (status ? `?status=${encodeURIComponent(status)}` : "")
    ).then((r) => r.members),

  /** `expiresOn` is the last valid day, YYYY-MM-DD; it may be in the past. */
  setMembershipExpiry: (id: string, expiresOn: string) =>
    apiFetch<void>(`/members/${id}/expiry`, { method: "PUT", body: { expiresOn } }),

  updateMemberRole: (id: string, role: "ADMIN" | "MEMBER") =>
    apiFetch<void>(`/members/${id}`, { method: "POST", body: { role } }),

  /** Superadmin only; the backend answers 409 when the number is taken. */
  setMemberNumber: (id: string, memberNumber: string) =>
    apiFetch<void>(`/members/${id}/number`, { method: "PUT", body: { memberNumber } }),

  deleteMember: (id: string) => apiFetch<void>(`/members/${id}`, { method: "DELETE" }),

  // ---- admin: events ----
  createEvent: (body: EventInput) => apiFetch<{ id: string }>("/events", { method: "POST", body }),
  updateEvent: (id: string, body: EventInput) =>
    apiFetch<void>(`/events/${id}`, { method: "PUT", body }),
  deleteEvent: (id: string) => apiFetch<void>(`/events/${id}`, { method: "DELETE" }),

  // ---- admin: announcements ----
  createAnnouncement: (title: string, description: string, isPublic: boolean) =>
    apiFetch<{ id: string }>("/announcements", {
      method: "POST",
      body: { title, description, is_public: isPublic },
    }),
  updateAnnouncement: (id: string, title: string, description: string, isPublic: boolean) =>
    apiFetch<void>(`/announcements/${id}`, {
      method: "PUT",
      body: { title, description, is_public: isPublic },
    }),
  deleteAnnouncement: (id: string) =>
    apiFetch<void>(`/announcements/${id}`, { method: "DELETE" }),

  // ---- admin: gallery ----
  createGalleryItem: (link: string, isPublic: boolean) =>
    apiFetch<{ id: string }>("/gallery", { method: "POST", body: { link, is_public: isPublic } }),
  updateGalleryItem: (id: string, isPublic: boolean) =>
    apiFetch<void>(`/gallery/${id}`, { method: "PUT", body: { is_public: isPublic } }),
  deleteGalleryItem: (id: string) => apiFetch<void>(`/gallery/${id}`, { method: "DELETE" }),
};
