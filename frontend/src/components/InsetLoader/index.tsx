import { Spinner } from "@goweb/ui";

export default function InsetLoader() {
  return (
    <section className="absolute inset-0 flex items-center justify-center">
      <Spinner />
    </section>
  );
}
