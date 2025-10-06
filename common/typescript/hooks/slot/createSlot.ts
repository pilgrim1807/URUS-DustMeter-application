import React from 'react';

type Element = JSX.Element | null;

type SlotProps<T> = {
  children?: T extends { __NONE: true } ? Element : (props: T) => Element;
  showChildren?: boolean;
  properties?: T;
};

type RendererProps<T> = T extends { __NONE: true } ? {
  childs?: React.ReactNode;
  children?: Element;
} : {
  childs?: React.ReactNode;
  children?: Element;
  properties: T;
};

export const createSlot = <T extends object = { __NONE: true }>() => {
  const Slot = ({ children, showChildren, properties }: SlotProps<T>): Element => {
    if (!showChildren || !children) {
      return null;
    }
    return typeof children === 'function' ? children(properties as T) : children;
  };

  const Renderer = ({ childs, properties, children: rendererChildren }: RendererProps<T>): Element => {
    const slotted = React.Children.toArray(childs).find((child) => {
      return React.isValidElement(child) && child.type === Slot;
    });

    if (!slotted || !React.isValidElement(slotted)) {
      return rendererChildren ?? null;
    }
    return React.cloneElement(slotted, { showChildren: true, properties } as {});
  };

  Slot.Renderer = Renderer;

  return Slot;
};
