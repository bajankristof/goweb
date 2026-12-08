import { Card } from "@goweb/ui";
import { useRouteError } from "react-router";

import { APIError, NetworkError } from "../../api";

export default function ErrorBoundary() {
  const error = useRouteError();
  console.error(error);

  let title = "Oops!";
  let message = "Sorry, an unexpected error has occurred.";

  if (error instanceof NetworkError) {
    title = "Network Error";
    message = error.message;
  } else if (error instanceof APIError) {
    title = error.statusText;
    message = error.message;
  }

  return (
    <section className="absolute inset-0 flex items-center justify-center p-4">
      <Card className="flex max-w-md flex-col gap-2 rounded-3xl p-8 text-center">
        <h1 className="font-semibold text-2xl tracking-tight">{title}</h1>
        <p className="text-muted-foreground">{message}</p>
      </Card>
    </section>
  );
}
