import React, { forwardRef } from 'react';
import { IconProps } from './types';

const HorizontalArrows = forwardRef<SVGSVGElement, IconProps>(({ color = 'currentColor', size = 24, ...rest }, ref) => {
  return (
    <svg
      ref={ref}
      width={size}
      height={size}
      viewBox="0 0 24 24"
      stroke={color}
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      {...rest}
    >
      <path
        d="M7 16L7 4M7 4L2 9M7 4L12 9M17 8V20M17 20L12 15M17 20L22 15"
        strokeWidth="1.5"
        strokeLinecap="round"
        strokeLinejoin="round"
        transform="matrix(0, -1, 1, 0, 0, 24)"
      />
    </svg>
  );
});

HorizontalArrows.displayName = 'HorizontalArrows';

export default HorizontalArrows;
