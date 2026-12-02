// A member has two identifiers. The internal `id` is in the card's QR code and
// never changes; the member number is printed on the card and a superadmin may
// change it.

/**
 * The member id inside a scanned QR payload. A member card encodes
 * `<origin>/admin/members/<id>`. Returns null for anything else, so a random QR
 * code is ignored.
 */
export function parseMemberId(text: string): string | null {
  try {
    const m = new URL(text.trim()).pathname.match(/^\/admin\/members\/(\d{1,18})\/?$/);
    return m ? m[1] : null;
  } catch {
    return null;
  }
}

/** A typed member number without leading zeros ("00012" → "12"), or null. */
export function parseMemberNumber(text: string): string | null {
  const m = text.trim().match(/^0*([1-9]\d{0,8})$/);
  return m ? m[1] : null;
}

/** The club never issues a number made only of 4s. */
export const isAllFours = (memberNumber: string) => /^4+$/.test(memberNumber);

/** How a member number is shown: "00012", or "—" before one is assigned. */
export const formatMemberNumber = (memberNumber: string) =>
  memberNumber ? memberNumber.padStart(5, "0") : "—";
