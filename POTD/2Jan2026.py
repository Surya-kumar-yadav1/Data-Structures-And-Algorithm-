class Solution:
    def secondHighest(self, s: str) -> int:

        fst = -1
        snd = -1

        for c in s:

            if c.isdigit():

                dig = int(c)

                if dig > fst:

                    snd = fst
                    fst = dig

                elif dig < fst and dig > snd:

                    snd = dig

        return snd
