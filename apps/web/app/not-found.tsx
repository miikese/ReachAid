import Link from "next/link";
export default function NotFound() {
  return (
    <div className="container content-page">
      <p className="eyebrow">LET’S FIND ANOTHER WAY</p>
      <h1>This page isn’t here.</h1>
      <p>
        The address may have changed. You can still explore the service
        directory.
      </p>
      <Link className="button" href="/explore/">
        Find support →
      </Link>
    </div>
  );
}
