interface ArtworkProps {
  url: string | null;
  title: string;
  round: boolean;
  hero?: boolean;
}

export function Artwork({ url, title, round, hero = false }: ArtworkProps) {
  const classes = ['art'];
  if (round) classes.push('round');
  if (hero && url === null) classes.push('hero');
  return (
    <div className={classes.join(' ')} aria-hidden="true">
      {url === null ? (
        <span className="sleeve" data-title={title} />
      ) : (
        <img src={url} alt="" loading="lazy" className="thumb-image" />
      )}
    </div>
  );
}
