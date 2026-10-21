import NotFound from "../not-found";
import Explore, { HelpPath, CategoryList } from "@/components/explore";
import Detail, { Report } from "@/components/detail";
import { AuthForm, Dashboard } from "@/components/account";
import { Provider, Admin } from "@/components/workspaces";
import { Information, Join } from "@/components/information";
import Security from "@/components/security";
import Organizations from "@/components/organizations";
import Complaints from "@/components/complaints";
import StaffWorkspace, {
  StaffInvitation,
  Notifications,
} from "@/components/staff";
const routes = [
  "about",
  "how-it-works",
  "explore",
  "services",
  "service",
  "organizations",
  "categories",
  "help-path",
  "report-an-issue",
  "providers/join",
  "partners",
  "trust-and-verification",
  "accessibility",
  "privacy",
  "terms",
  "contact",
  "login",
  "register",
  "forgot-password",
  "reset-password",
  "verify-email",
  "dashboard",
  "dashboard/saved",
  "dashboard/reports",
  "dashboard/settings",
  "dashboard/privacy",
  "dashboard/security",
  "dashboard/complaints",
  "dashboard/complaints/new",
  "dashboard/notifications",
  "staff-invitation",
  "admin/complaints",
  "admin/account-requests",
  "admin/account-requests/new",
  "super-admin",
  "super-admin/admins",
  "super-admin/admins/create",
  "super-admin/requests",
  "super-admin/seats",
  "super-admin/complaints",
  "super-admin/categories",
  "super-admin/audit-logs",
  "provider",
  "provider/organization",
  "provider/services",
  "provider/verification",
  "admin",
  "admin/users",
  "admin/verifications",
  "admin/claims",
  "admin/changes",
  "admin/transfers",
  "admin/appeals",
  "admin/listings",
  "admin/operations",
  "admin/moderation",
  "admin/analytics",
  "admin/audit-logs",
  "not-found",
];
export const dynamicParams = false;
export function generateStaticParams() {
  return routes.map((route) => ({ path: route.split("/") }));
}
export async function generateMetadata({
  params,
}: {
  params: Promise<{ path: string[] }>;
}) {
  const { path } = await params;
  return {
    title: path
      .at(-1)!
      .replaceAll("-", " ")
      .replace(/^./, (c) => c.toUpperCase()),
  };
}
export default async function Page({
  params,
}: {
  params: Promise<{ path: string[] }>;
}) {
  const { path } = await params;
  const page = path.join("/");
  if (page === "not-found") return <NotFound />;
  if (page === "explore" || page === "services") return <Explore />;
  if (page === "service") return <Detail />;
  if (page === "help-path") return <HelpPath />;
  if (page === "categories") return <CategoryList />;
  if (page === "report-an-issue") return <Report />;
  if (page === "organizations") return <Organizations />;
  if (
    [
      "login",
      "register",
      "forgot-password",
      "reset-password",
      "verify-email",
    ].includes(page)
  )
    return <AuthForm page={page} />;
  if (page === "dashboard/security") return <Security />;
  if (page === "dashboard/notifications") return <Notifications />;
  if (page.startsWith("dashboard/complaints"))
    return <Complaints create={page.endsWith("new")} />;
  if (page === "admin/complaints") return <Complaints mode="admin" />;
  if (page === "super-admin/complaints") return <Complaints mode="super" />;
  if (page === "staff-invitation") return <StaffInvitation />;
  if (
    page.startsWith("super-admin") ||
    page.startsWith("admin/account-requests")
  )
    return <StaffWorkspace page={page} />;
  if (page.startsWith("dashboard")) return <Dashboard page={page} />;
  if (page === "provider" || page.startsWith("provider/")) return <Provider />;
  if (page === "admin" || page.startsWith("admin/"))
    return <Admin page={page} />;
  if (page === "providers/join") return <Join />;
  return <Information page={page} />;
}
