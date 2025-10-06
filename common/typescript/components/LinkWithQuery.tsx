import React from 'react';
import { Link, LinkProps, useLocation } from 'react-router-dom';

interface LinkPropTypes extends LinkProps {
	to: string;
	children?: React.ReactNode;
}

export const LinkWithQuery: React.FC<LinkPropTypes> = ({to, children, ...props }) => {
	const { search } = useLocation();

	return (
		<Link to={{
			pathname: to,
			search: search,
		}} {...props}>
			{children}
		</Link>
	);
};

export default LinkWithQuery;
