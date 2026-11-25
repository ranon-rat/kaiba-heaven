import { getUser } from "./api/users.js";
import { Role } from "./api/roles.js";
import type { User } from "./api/types.js";

export function canEditUser(viewer: User, target: User): boolean {
  if (viewer.role_id === Role.Superadmin) {
    return true;
  }
  if (viewer.role_id === Role.Admin) {
    return target.role_id === Role.Normal;
  }
  return viewer.id === target.id;
}

export function canDisableUser(viewer: User, target: User): boolean {
  if (viewer.id === target.id) {
    return false;
  }
  return viewer.role_id === Role.Superadmin || (viewer.role_id === Role.Admin && target.role_id === Role.Normal);
}

export function roleLabel(role: Role): string {
  switch (role) {
    case Role.Superadmin:
      return "Superadmin";
    case Role.Admin:
      return "Admin";
    default:
      return "Member";
  }
}

export async function canManageContent(viewer: User, ownerID: number | null): Promise<boolean> {
  if (viewer.role_id === Role.Superadmin) {
    return true;
  }
  if (viewer.role_id === Role.Normal) {
    return viewer.id === ownerID;
  }
  if (viewer.role_id !== Role.Admin) {
    return false;
  }
  if (ownerID === null || ownerID === viewer.id) {
    return true;
  }
  try {
    return (await getUser(ownerID)).role_id === Role.Normal;
  } catch {
    return false;
  }
}
