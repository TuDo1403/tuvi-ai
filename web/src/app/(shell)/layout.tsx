import { ChartProvider } from "@/components/shell/ChartProvider";
import { AppShell } from "@/components/shell/AppShell";

export default function ShellLayout({ children }: { children: React.ReactNode }) {
  return (
    <ChartProvider>
      <AppShell>{children}</AppShell>
    </ChartProvider>
  );
}
