import MemberNav from './member-nav';
import './member-nav.css';

export default function MemberLayout({ children }) {
  return <><MemberNav />{children}</>;
}
