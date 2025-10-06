import React, { memo, useCallback, useEffect, useState, useMemo } from 'react';
import * as ReactDOM from 'react-dom';

export type Modal = React.FunctionComponent<any>;
export interface ModalContextT {
    showModal(key: string, component: Modal): void;
    hideModal(key: string): void;
}

const invariantViolationError = () => {
    throw new Error(
        'Attempted to call useModal outside of modal context',
    );
};
export const ModalContext = React.createContext<ModalContextT>({
    showModal: invariantViolationError,
    hideModal: invariantViolationError
});

export const ModalProvider: React.FC<{
    container?: Element;
    rootComponent?: React.ComponentType<any>;
    children?: React.ReactNode;
}> = ({ container, rootComponent, children }) => {
    const [modals, setModals] = useState<Record<string, Modal>>({});

    const showModal = useCallback((key: string, modal: Modal) => {
        setModals(modals => ({
            ...modals,
            [key]: modal
        }))
    }, []);

    const hideModal = useCallback((key: string) => {
        setModals(modals => {
            if (!modals[key]) {
                return modals;
            }
            const newModals = { ...modals };
            delete newModals[key];
            return newModals;
        });
    }, []);

    const contextValue = useMemo(() => ({ showModal, hideModal }), []);

    return (
        <ModalContext.Provider value={contextValue}>
            <React.Fragment>
                {children}
                <ModalsRenderer
                    modals={modals}
                    component={rootComponent}
                    container={container} />
            </React.Fragment>
        </ModalContext.Provider>
    );
};

const ModalsRenderer = memo(({
    modals,
    container,
    component: RootComponent = React.Fragment
}: {
    modals: Record<string, Modal>,
    container?: Element;
    component?: React.ComponentType<any>;
}) => {
    const [mountNode, setMountNode] = useState<Element | undefined>(undefined);

    useEffect(() => {
        setMountNode(container || document.body)
    });

    if (mountNode) {
        return ReactDOM.createPortal(
            <RootComponent>
                {Object.keys(modals).map(key => (
                <RenderModal key={key} component={modals[key]} />
                ))}
            </RootComponent>,
            mountNode
        );
    }

    return null;
});

const RenderModal = memo(({ component, ...rest }: {
    component: Modal;
}) => component(rest));
