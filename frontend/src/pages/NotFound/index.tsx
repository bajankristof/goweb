import { Card } from "@goweb/ui";

export default function NotFound() {
  return (
    <main className="absolute inset-0 flex items-center justify-center p-4">
      <Card className="flex max-w-md flex-col gap-2 rounded-3xl p-8 text-center">
        <p className="font-semibold text-5xl text-primary tracking-tight">
          404
        </p>
        <h1 className="font-semibold text-2xl tracking-tight">Not Found</h1>
        <p className="text-muted-foreground">
          The page you are looking for does not exist.
        </p>
      </Card>
    </main>
  );
}
