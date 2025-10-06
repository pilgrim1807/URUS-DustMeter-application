import React, { useCallback, useRef } from 'react';
import { useDebounce } from 'use-debounce';

// LastElementObserver is a React component that takes a callback that can be used to
// observe the last element in a list.
// It is useful for lazy loading of elements in a list.
// It is also useful for infinite scrolling.
// It is based on the IntersectionObserver attached to the last element in a list.
export const LastElementObserver: React.FC<{
  onLastElement: () => void;
  debounceTimeout?: number;
  observe?: boolean;
  children?: React.ReactNode;
}> = ({ onLastElement, debounceTimeout, observe, children }) => {
  const [onLastElementDebounce] = useDebounce(onLastElement, debounceTimeout || 500);

  const observer = useRef<IntersectionObserver>();
  const lastElementRef = useCallback(
    (node: HTMLElement) => {
      observer.current && observer.current.disconnect();

      if (observe || observe === undefined) {
        // create IntersectionObserver
        observer.current = new IntersectionObserver(async (entries) => {
          if (entries[0].isIntersecting) {
            onLastElementDebounce();
            observer.current && observer.current.disconnect();
          }
        });
      }

      // attach node to observer
      node && observer.current && observer.current.observe(node);
    },
    [observe]
  );

  if (children) {
    const count = React.Children.count(children);

    // attach ref to react element
    const attachRef = (child: React.ReactElement) =>
      React.cloneElement(child, {
        ref: (ref: HTMLElement) => lastElementRef(ref),
      });

    // map components children and attach ref to last element
    const renderChildren = () =>
      React.Children.map(children, (child, index) => {
        if (index == count - 1 && child && React.isValidElement(child)) {
          return attachRef(child);
        }

        return child;
      }) || [];

    return <>{renderChildren()}</>;
  }

  return null;
};
