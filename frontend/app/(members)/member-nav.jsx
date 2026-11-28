'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';

const pages = [
  { href: '/dashboard', label: 'Dashboard' },
  { href: '/vote', label: 'Practice ballot' },
  { href: '/stats', label: 'Statistics' },
  { href: '/settings', label: 'Settings' },
];

export default function MemberNav() {
  const pathname = usePathname();
  return (
    <nav className="member-nav" aria-label="Member navigation">
      <span className="member-nav-label">MEMBER AREA</span>
      <div className="member-nav-links">
        {pages.map(({ href, label }) => (
          <Link key={href} href={href} aria-current={pathname === href ? 'page' : undefined}>
            {label}
          </Link>
        ))}
      </div>
    </nav>
  );
}
