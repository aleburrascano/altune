interface ThumbProps {
  url: string | null;
  round: 'round' | 'square';
  large?: boolean;
}

export function Thumb({ url, round, large = false }: ThumbProps) {
  const shape = round === 'round' ? 'thumb thumb-round' : 'thumb';
  return (
    <div className={large ? `${shape} np-cover` : shape} aria-hidden="true">
      {url !== null && <img src={url} alt="" loading="lazy" className="thumb-image" />}
    </div>
  );
}
