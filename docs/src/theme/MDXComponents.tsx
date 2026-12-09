import MDXComponents from '@theme-original/MDXComponents';
import VersionedExample from '@site/src/components/VersionedExample';

// Register globally: the generated api md uses this on every Response
// section, and docgen already emits its own imports for everything else.
export default {
  ...MDXComponents,
  VersionedExample,
};
