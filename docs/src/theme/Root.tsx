import React from 'react';
import { MatrixProvider } from '@site/src/lib/matrixStore';

// Wraps the whole site so the version selection is shared across pages.
export default function Root({ children }: { children: React.ReactNode }): React.ReactElement {
  return <MatrixProvider>{children}</MatrixProvider>;
}
