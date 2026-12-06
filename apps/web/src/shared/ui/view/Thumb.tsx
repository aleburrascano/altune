interface ThumbProps {
  url: string | null;
  round: 'round' | 'square';
}

export function Thumb({ url, round }: ThumbProps) {
  return (
    <div className={round === 'round' ? 'thumb thumb-round' : 'thumb'} aria-hidden="true">
      {url !== null && <img src={url} alt="" loading="lazy" className="thumb-image" />}
    </div>
  );
}
