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

import type { INodeProperties, IExecuteFunctions, INodeExecutionData } from 'n8n-workflow';
import { NodeOperationError } from 'n8n-workflow';
import { proboApiRequest } from '../../GenericFunctions';

export const description: INodeProperties[] = [
	{
		displayName: 'Treatment Plan ID',
		name: 'treatmentPlanId',
		type: 'string',
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
				operation: ['recordAcceptance'],
			},
		},
		default: '',
		description:
			'The ID of the treatment plan to sign off. Its treatment must be Accepted, and its owner cannot sign it off.',
		required: true,
	},
	{
		displayName: 'Justification',
		name: 'justification',
		type: 'string',
		typeOptions: {
			rows: 4,
		},
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
				operation: ['recordAcceptance'],
			},
		},
		default: '',
		description: 'Why the risk is accepted',
		required: true,
	},
	{
		displayName: 'Additional Fields',
		name: 'additionalFields',
		type: 'collection',
		placeholder: 'Add Field',
		default: {},
		displayOptions: {
			show: {
				resource: ['treatmentPlan'],
				operation: ['recordAcceptance'],
			},
		},
		options: [
			{
				displayName: 'Conditions',
				name: 'conditions',
				type: 'string',
				typeOptions: {
					rows: 4,
				},
				default: '',
				description: 'Conditions attached to the acceptance',
			},
			{
				displayName: 'Expires At',
				name: 'expiresAt',
				type: 'dateTime',
				default: '',
				description: 'When the acceptance must be reviewed',
			},
		],
	},
];

export async function execute(
	this: IExecuteFunctions,
	itemIndex: number,
): Promise<INodeExecutionData> {
	const treatmentPlanId = this.getNodeParameter('treatmentPlanId', itemIndex) as string;
	const justification = this.getNodeParameter('justification', itemIndex) as string;
	const additionalFields = this.getNodeParameter('additionalFields', itemIndex, {}) as {
		conditions?: string;
		expiresAt?: string;
	};

	const query = `
		mutation RecordTreatmentPlanAcceptance($input: RecordTreatmentPlanAcceptanceInput!) {
			recordTreatmentPlanAcceptance(input: $input) {
				treatmentPlan {
					id
					treatment
					acceptance {
						approver {
							id
							fullName
						}
						justification
						conditions
						acceptedAt
						expiresAt
					}
				}
			}
		}
	`;

	const input: Record<string, unknown> = { treatmentPlanId, justification };
	if (additionalFields.conditions) input.conditions = additionalFields.conditions;
	if (additionalFields.expiresAt) {
		// The date picker sends a datetime without an offset. Read it as UTC,
		// as the console stores calendar days, so every worker sends the same day.
		const value = additionalFields.expiresAt;
		const hasOffset = /(?:Z|[+-]\d{2}:?\d{2})$/i.test(value);
		const expiresAt = new Date(hasOffset ? value : `${value.includes('T') ? value : `${value}T00:00:00`}Z`);
		if (Number.isNaN(expiresAt.getTime())) {
			throw new NodeOperationError(this.getNode(), 'Expires At is not a valid date', { itemIndex });
		}
		input.expiresAt = expiresAt.toISOString();
	}

	const responseData = await proboApiRequest.call(this, query, { input });

	return {
		json: responseData,
		pairedItem: { item: itemIndex },
	};
}
