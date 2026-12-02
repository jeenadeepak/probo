// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

import type { IDataObject, IExecuteFunctions, INodeExecutionData, INodeProperties } from 'n8n-workflow';
import { proboApiRequest } from '../../GenericFunctions';
import { documentLocator, documentVersionLocator, organizationLocator } from '../../locators';

export const description: INodeProperties[] = [
	organizationLocator({
		resource: ['document'],
		operation: ['compareVersions'],
		required: false,
		description: 'Organization to search in. Leave this empty when entering IDs.',
	}),
	documentLocator({
		resource: ['document'],
		operation: ['compareVersions'],
		required: false,
		description: 'Document to search versions in. Leave this empty when entering version IDs.',
	}),
	documentVersionLocator({
		resource: ['document'],
		operation: ['compareVersions'],
		description: 'The version to compare. Search the list, or enter an ID.',
	}),
	documentVersionLocator({
		name: 'baseVersionId',
		displayName: 'Base Version',
		resource: ['document'],
		operation: ['compareVersions'],
		required: false,
		description:
			'Version of the same document to compare with. Leave this empty to compare with the most recent earlier approved version, or else the most recent earlier published version.',
	}),
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const documentVersionId = this.getNodeParameter('documentVersionId', itemIndex, '', {
		extractValue: true,
	}) as string;
	const baseVersionId = this.getNodeParameter('baseVersionId', itemIndex, '', {
		extractValue: true,
	}) as string;

	const query = `
		query CompareDocumentVersions($documentVersionId: ID!, $baseVersionId: ID) {
			node(id: $documentVersionId) {
				... on DocumentVersion {
					changes(baseVersionId: $baseVersionId) {
						baseVersion {
							id
							title
							major
							minor
							changelog
						}
						version {
							id
							title
							major
							minor
							changelog
						}
						propertyChanges {
							property
							oldValue
							newValue
						}
						blocks {
							change
							blockType
							headingLevel
							segments {
								change
								text
							}
						}
						changedBlockCount
					}
				}
			}
		}
	`;

	const responseData = await proboApiRequest.call(this, query, {
		documentVersionId,
		baseVersionId: baseVersionId || null,
	});
	const data = responseData.data as IDataObject | undefined;
	const node = data?.node as IDataObject | undefined;

	return {
		json: {
			documentVersionId,
			changes: (node?.changes as IDataObject | null | undefined) ?? null,
		},
		pairedItem: { item: itemIndex },
	};
}
