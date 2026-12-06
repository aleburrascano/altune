import { Link } from 'react-router-dom';

export function NotFoundScreen() {
  return (
    <section aria-labelledby="not-found-title" className="grid gap-2">
      <h1 id="not-found-title" className="text-2xl font-semibold">
        Page not found
      </h1>
      <p>
        There is nothing at this address.{' '}
        <Link to="/" className="underline">
          Go to Home
        </Link>
      </p>
    </section>
  );
}
