import { strings } from '@generated/strings';
import { Icon } from '@shared/icons';
import { SEARCH_PATH } from '@shared/routes';
import { Link } from 'react-router-dom';

export function FindMusicLink() {
  return (
    <Link to={SEARCH_PATH} className="btn">
      <Icon name="search" size={18} />
      {strings.library.find.action}
    </Link>
  );
}
